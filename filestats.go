/*
Package filestats calculates basic statistics from multiline unicode text files. Statistics collected are:

median and standard deviation of line lengths (in unicode characters),
median and standard deviation of number of words per line (seperated by any unicode whitespace),
total number of duplicate lines found (two identical lines will count as 1 duplicate, three identical lines counts as 2 duplicates, etc), and
total number of lines found containing each given keyword (keyword processing is optional and requires an additional input file specifying the keywords).
*/
package filestats

import (
	"bufio"
	"bytes"
	"io"
	"io/ioutil"
	"log"
	"math"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/axiomhq/hyperloglog"
	"gonum.org/v1/gonum/stat"
)

type rawStats struct {
	approx                            bool
	numLines                          int
	uniqueLines                       map[string]bool
	approxUnique                      *hyperloglog.Sketch
	lineRuneLengths, lineTokenLengths []float64
	foundKeywords                     map[string]int
}

//ProcessInputFiles calculates statistics for the given files
func ProcessInputFiles(filePaths []string, keywordPath string, approx bool, parallelism int) Stats {
	runtime.GOMAXPROCS(parallelism)

	keywords := parseKeywords(keywordPath)

	raw := rawStats{approx: approx}
	raw = processInput(filePaths, raw, keywords, parallelism)
	return calcStats(raw)
}

func processInput(filePaths []string, raw rawStats, keywords func() map[string]int, parallelism int) rawStats {
	if raw.numLines == 0 {
		raw.foundKeywords = keywords()
	}
	//Spawn N goroutines to consume lines and produce rawStats
	parallelResults := make([]chan rawStats, parallelism)
	lines := spawnProcessors(func() rawStats { return rawStats{approx: raw.approx, foundKeywords: keywords()} }, parallelResults)

	var wg sync.WaitGroup
	//Spawn N goroutines (capped to number of files) to consume filepaths and produce lines
	fileChan := make(chan string)
	for i := 0; i < parallelism && i < len(filePaths); i++ {
		wg.Add(1)
		go readLines(fileChan, lines, &wg)
	}

	//Produce the filepaths
	//Since filepaths is not buffered, this will block until a readLines consumer is ready
	for _, path := range filePaths {
		fileChan <- path
	}
	close(fileChan)
	wg.Wait()
	close(lines)

	//Consume the rawStats (this will block until each line processor is done)
	return aggregateResults(raw, parallelResults)
}

func spawnProcessors(in func() rawStats, out []chan rawStats) chan []byte {
	lines := make(chan []byte, 100)
	for i := range out {
		out[i] = make(chan rawStats)
		go processLines(lines, in(), out[i])
	}
	return lines
}

//parseKeywords parses the given keyword file, and returns
//a function that will construct a new instance of the
//map each time it is called. The returned function
//will return nil if there is an error parsing the file
func parseKeywords(filepath string) func() map[string]int {
	errorFn := func() map[string]int { return nil }
	if filepath == "" {
		log.Print("filestats: no keyword file specified")
		return errorFn
	}
	dat, err := ioutil.ReadFile(filepath)
	if err != nil {
		log.Printf("filestats: keyword ReadFile error: %v", err)
		return errorFn
	}

	lines := bytes.SplitAfter(dat, []byte("\n"))

	keywords := make([]string, len(lines))

	for i, line := range lines {
		keywords[i] = strings.TrimSpace(string(line))
	}

	return func() map[string]int {
		keymap := make(map[string]int)
		for _, k := range keywords {
			keymap[k] = 0
		}
		return keymap
	}
}

func readLines(filepaths <-chan string, lines chan<- []byte, wg *sync.WaitGroup) {
	defer wg.Done()
	for filepath := range filepaths {
		f, err := os.Open(filepath)
		if err != nil {
			log.Printf("filestats: input file Open error: %v", err)
			return
		}
		defer f.Close()

		reader := bufio.NewReader(f)

		// var m runtime.MemStats
		// runtime.ReadMemStats(&m)
		// baseMem, maxMem := m.HeapInuse, uint64(0)

		for i := 0; true; i++ {
			line, err := reader.ReadBytes('\n')
			if err == nil {
				//A nil error guarantees that our line ends in \n, which we don't want to count in our stats
				line = line[:len(line)-1]
			}

			lines <- line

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
	}
}

func processLines(in <-chan []byte, out rawStats, done chan<- rawStats) {
	//We have to write to the done channel before exiting, otherwise aggregateResults will deadlock
	defer func() { done <- out }()
	if out.approx {
		out.approxUnique = hyperloglog.New()
	} else {
		out.uniqueLines = make(map[string]bool)
	}

	tokens := make([][]byte, 0, 32)
	var runes int

	for line := range in {
		out.numLines++

		if out.approx {
			out.approxUnique.Insert(line)
		} else {
			out.uniqueLines[byteSlice2String(line)] = true
		}

		tokens, runes = getTokensAndRunes(line, tokens)

		out.lineRuneLengths = append(out.lineRuneLengths, float64(runes))
		out.lineTokenLengths = append(out.lineTokenLengths, float64(len(tokens)))

		findKeywords(tokens, out.foundKeywords)
	}
}

func aggregateResults(base rawStats, results []chan rawStats) rawStats {
	if base.numLines == 0 {
		if base.approx {
			base.approxUnique = hyperloglog.New()
		} else {
			base.uniqueLines = make(map[string]bool)
		}
	}
	for _, resultChan := range results {
		result := <-resultChan
		close(resultChan)
		base.numLines += result.numLines
		if base.approx {
			base.approxUnique.Merge(result.approxUnique)
		} else {
			for l := range result.uniqueLines {
				base.uniqueLines[l] = true
			}
		}
		base.lineRuneLengths = append(base.lineRuneLengths, result.lineRuneLengths...)
		base.lineTokenLengths = append(base.lineTokenLengths, result.lineTokenLengths...)
		for k, v := range result.foundKeywords {
			if v > 0 {
				v0 := base.foundKeywords[k]
				base.foundKeywords[k] = v0 + v
			}
		}
	}
	return base
}

// Decodes the runes in s, and splits them based on unicode whitespace
// The storage passed in is used if it's large enough, otherwise a new
// slice is allocated
func getTokensAndRunes(s []byte, storage [][]byte) ([][]byte, int) {
	return fields(s, storage)
}

func findKeywords(tokens [][]byte, keywords map[string]int) {
	used := make(map[string]bool)
	for _, t := range tokens {
		if cnt, isKey := keywords[string(t)]; isKey {
			if _, isUsed := used[string(t)]; !isUsed {
				s := byteSlice2String(t)
				used[s] = true
				keywords[s] = cnt + 1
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
		return (xs[n/2-1] + xs[n/2]) / 2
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
