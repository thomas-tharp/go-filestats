package filestats

import (
	"bufio"
	"bytes"
	"io"
	"io/ioutil"
	"log"
	"math"
	"os"
	"sort"
	"strings"
	"unicode"

	"github.com/axiomhq/hyperloglog"
	"github.com/gonum/stat"
)

/*
things to track:
total number duplicated lines
 - we either need to keep all lines in memory, or use an approximator (hyperloglog?)
 per line:
	-median length
		-need to either keep all line lengths seen, with either a post-calc, or use a more complicated online alg.
	-std of length
	-median number of tokens
	-std of number of tokens
per keyword:
	-total number of lines containing keyword (assuming Keywords do not contain whitespace (i.e. Keywords are tokens))


process:
read entire keyword file into a keyword map
read (first) input file
	read line
		check for duplicated line (however we decide to do that)
		save line length
		tokenize line
		save number of tokens
		check for any Keywords
*/

//ProcessInputFiles calculates statistics for the given files
func ProcessInputFiles(filePaths []string, keywordPath string, approx bool) Stats {
	keywords := parseKeywords(keywordPath)
	out := rawStats{approx: approx, foundKeywords: keywords}
	for _, path := range filePaths {
		out = processInput(path, out)
	}
	return calcStats(out)
}

func parseKeywords(filepath string) map[string]int {
	if filepath == "" {
		log.Print("filestats: no keyword file specified")
		return nil
	}
	dat, err := ioutil.ReadFile(filepath)
	if err != nil {
		log.Printf("filestats: keyword ReadFile error: %v", err)
		return nil
	}

	lines := bytes.SplitAfter(dat, []byte("\n"))

	keymap := make(map[string]int)

	for _, line := range lines {
		keymap[strings.TrimSpace(string(line))] = 0
	}

	return keymap
}

type rawStats struct {
	approx                            bool
	numLines                          int
	uniqueLines                       map[string]bool
	approxUnique                      *hyperloglog.Sketch
	lineRuneLengths, lineTokenLengths []float64
	foundKeywords                     map[string]int
}

func processInput(filepath string, out rawStats) rawStats {
	f, err := os.Open(filepath)
	if err != nil {
		log.Printf("filestats: input file Open error: %v", err)
		return out
	}
	defer f.Close()

	if out.numLines == 0 {
		if out.approx {
			out.approxUnique = hyperloglog.New()
		} else {
			out.uniqueLines = make(map[string]bool)
		}
	}

	reader := bufio.NewReader(f)

	// var m runtime.MemStats
	// runtime.ReadMemStats(&m)
	// baseMem, maxMem := m.HeapInuse, uint64(0)
	tokens := make([]string, 0, 32)

	for i := 0; true; i++ {
		line, err := reader.ReadString('\n')
		if err == nil {
			//A null error gaurantees that our line ends in \n, which we don't want to count in our stats
			line = line[:len(line)-1]
		}

		out.numLines++

		if out.approx {
			out.approxUnique.Insert([]byte(line))
		} else {
			out.uniqueLines[line] = true
		}

		tokens = getTokens(line, tokens)

		out.lineRuneLengths = append(out.lineRuneLengths, float64(len(line)))
		out.lineTokenLengths = append(out.lineTokenLengths, float64(len(tokens)))

		findKeywords(tokens, out.foundKeywords)
		// for foundKeyword := range findKeywords(tokens, Keywords) {
		// 	x, _ := out.foundKeywords[foundKeyword]
		// 	out.foundKeywords[foundKeyword] = x + 1
		// }

		// if m.HeapInuse-baseMem > maxMem {
		// 	maxMem = m.HeapInuse - baseMem
		// }

		// runtime.ReadMemStats(&m)

		if err == io.EOF {
			break
		}

		if err != nil {
			log.Printf("error reading %v, line %v: %v", filepath, i, err)
		}
	}
	// log.Printf("filestats: %v, %v (base, max) used", humanize.Bytes(baseMem), humanize.Bytes(baseMem+maxMem))
	return out
}

func countTokens(s string) int {
	n := 0
	wasSpace := true
	for _, r := range s {
		isSpace := unicode.IsSpace(r)
		if wasSpace && !isSpace {
			n++
		}
		wasSpace = isSpace
	}
	return n
}

func getTokens(s string, tokens []string) []string {

	return fields(s, tokens)
}

func findKeywords(tokens []string, keywords map[string]int) {
	used := make(map[string]bool)
	for _, t := range tokens {
		if cnt, isKey := keywords[t]; isKey {
			if _, isUsed := used[t]; !isUsed {
				used[t] = true
				keywords[t] = cnt + 1
			}
		}
	}
}

//KeywordCount represents a keyword, and the number of lines on which that keyword appeared
type KeywordCount struct {
	Keyword string
	Count   int
}

//Stats that were gathered from all the input files combined
type Stats struct {
	approx                                   bool
	DupLines                                 int
	MedRunes, StdRunes, MedTokens, StdTokens float64
	Keywords                                 []KeywordCount
}

func getMedian(xs []float64) float64 {
	n := len(xs)
	if n == 0 {
		return math.NaN()
	} else if n%2 == 1 {
		return xs[n/2]
	} else {
		return (xs[n/2] + xs[n/2+1]) / 2
	}
}

func calcStats(raw rawStats) Stats {
	stats := Stats{approx: raw.approx}
	if raw.numLines < 1 {
		return stats
	}
	var uniqueLines uint64
	if stats.approx {
		uniqueLines = raw.approxUnique.Estimate()
		if uniqueLines > uint64(raw.numLines) {
			uniqueLines = uint64(raw.numLines)
		}
	} else {
		uniqueLines = uint64(len(raw.uniqueLines))
	}

	stats.DupLines = int(uint64(raw.numLines) - uniqueLines)
	sort.Float64s(raw.lineRuneLengths)
	stats.MedRunes = getMedian(raw.lineRuneLengths)
	stats.StdRunes = stat.StdDev(raw.lineRuneLengths, nil)
	sort.Float64s(raw.lineTokenLengths)
	stats.MedTokens = getMedian(raw.lineTokenLengths)
	stats.StdTokens = stat.StdDev(raw.lineTokenLengths, nil)
	for k, v := range raw.foundKeywords {
		if v > 0 {
			stats.Keywords = append(stats.Keywords, KeywordCount{k, v})
		}
	}
	sort.Slice(stats.Keywords, func(i, j int) bool {
		return stats.Keywords[i].Keyword < stats.Keywords[j].Keyword
	})
	return stats
}
