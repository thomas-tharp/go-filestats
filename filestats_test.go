package filestats

import (
	"math"
	"reflect"
	"testing"

	"github.com/axiomhq/hyperloglog"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func getKeywordmap(keywords ...map[string]int) map[string]int {
	base := map[string]int{
		"key":       0,
		"words":     0,
		"are":       0,
		"really":    0,
		"important": 0,
		"you":       0,
		"don't":     0,
		"even":      0,
		"know":      0,
		"𠜎𠜱":	     0,
	}
	if len(keywords) > 0 {
		for k, v := range keywords[0] {
			base[k] = v
		}
	}
	return base
}

func getEmptyKeymap() map[string]int { return getKeywordmap() }

var parseKeywordTests = []struct {
	in  string
	out map[string]int
}{
	{"notarealfile", nil},
	{"keywords.txt", getKeywordmap()},
}

func TestParseKeywords(t *testing.T) {
	for _, test := range parseKeywordTests {
		t.Run(test.in, func(t *testing.T) {
			got := parseKeywords(test.in)()
			if !reflect.DeepEqual(got, test.out) {
				t.Errorf("got %v, want %v", got, test.out)
			}
		})
	}
}

var tokenTests = []struct {
	in  string
	out [][]byte
}{
	{"", [][]byte{}},
	{" ", [][]byte{}},
	{"\t", [][]byte{}},
	{"hello", [][]byte{[]byte("hello")}},
	{"hello there", [][]byte{[]byte("hello"), []byte("there")}},
	{" hello there ", [][]byte{[]byte("hello"), []byte("there")}},
	{"this is a really long sentence.and this is another one", [][]byte{[]byte("this"), []byte("is"), []byte("a"), []byte("really"), []byte("long"), []byte("sentence.and"), []byte("this"), []byte("is"), []byte("another"), []byte("one")}},
	{" 𠜎𠜱　𠝹 ", [][]byte{[]byte("𠜎𠜱"), []byte("𠝹")}},
}

func TestGetTokens(t *testing.T) {
	for _, test := range tokenTests {
		t.Run(test.in, func(t *testing.T) {
			if got, _ := getTokensAndRunes([]byte(test.in), nil); !cmp.Equal(got, test.out, cmpopts.EquateEmpty()) {
				t.Errorf("got %v, want %v", got, test.out)
			}
		})
	}
}

var findKeywordTests = []struct {
	in  string
	out map[string]int
}{
	{"This is a line", getKeywordmap()},
	{"", getKeywordmap()},
	{"This is a line with key words", getKeywordmap(map[string]int{"key": 1, "words": 1})},
	{"This is an important line", getKeywordmap(map[string]int{"important": 1})},
	{"𠜎𠜱𠝹𠱓𠱸𠲖𠳏𠳕𠴕𠵼𠵿𠸎𠸏𠹷𠺝𠺢𠻗𠻹𠻺𠼭𠼮𠽌𠾴𠾼𠿪𡁜𡁯𡁵𡁶𡁻𡃁𡃉𡇙𢃇𢞵𢫕𢭃𢯊𢱑𢱕𢳂𢴈𢵌𢵧𢺳𣲷𤓓𤶸𤷪𥄫𦉘𦟌𦧲𦧺𧨾𨅝𨈇𨋢𨳊𨳍𨳒𩶘",
		getEmptyKeymap()},
	{" 𠜎𠜱　𠝹 ", getKeywordmap(map[string]int{"𠜎𠜱": 1})},
}

func TestFindKeywords(t *testing.T) {
	for _, test := range findKeywordTests {
		t.Run(test.in, func(t *testing.T) {
			keymap := getKeywordmap()
			tokens, _ := getTokensAndRunes([]byte(test.in), nil)
			if findKeywords(tokens, keymap); !reflect.DeepEqual(keymap, test.out) {
				t.Errorf("got %v, want %v", keymap, test.out)
			}
		})
	}
}

//approxEqual returns true if two HyperLogLog estimates are within the margin of error (1%) of each other
func approxEqual(a, b float64) bool {
	var pct float64
	if a > b {
		pct = (a - b) / b
	} else {
		pct = (b - a) / b
	}
	return pct < 0.01
}

var sortFloats = cmpopts.SortSlices(func(a, b float64) bool { return a < b })

func (a rawStats) Equal(b rawStats) bool {
	if a.approx != b.approx {
		return false
	}
	if a.approx {
		if a.approxUnique != nil && b.approxUnique != nil {
			if !approxEqual(float64(a.approxUnique.Estimate()), float64(b.approxUnique.Estimate())) {
				return false
			}
		} else if a.approxUnique != nil || b.approxUnique != nil {
			return false
		}
	} else if !cmp.Equal(a.uniqueLines, b.uniqueLines, cmpopts.EquateEmpty()) {
		return false
	}
	if a.numLines != b.numLines ||
		!cmp.Equal(a.lineRuneLengths, b.lineRuneLengths, floatCmp, sortFloats) ||
		!cmp.Equal(a.lineTokenLengths, b.lineTokenLengths, floatCmp, sortFloats) ||
		!cmp.Equal(a.foundKeywords, b.foundKeywords) {
		return false
	}
	return true
}

var emptyRawStats = rawStats{
	false,
	0,
	map[string]bool{},
	nil,
	[]float64{},
	[]float64{},
	map[string]int{},
}

var emptyApproxRawStats = rawStats{
	true,
	0,
	nil,
	hyperloglog.New(),
	[]float64{},
	[]float64{},
	map[string]int{},
}

var testInputRawStats = rawStats{
	numLines: 8,
	uniqueLines: map[string]bool{
		"This is a line":                true,
		"":                              true,
		"This is a line with key words": true,
		"This is an important line":     true,
		"𠜎𠜱𠝹𠱓𠱸𠲖𠳏𠳕𠴕𠵼𠵿𠸎𠸏𠹷𠺝𠺢𠻗𠻹𠻺𠼭𠼮𠽌𠾴𠾼𠿪𡁜𡁯𡁵𡁶𡁻𡃁𡃉𡇙𢃇𢞵𢫕𢭃𢯊𢱑𢱕𢳂𢴈𢵌𢵧𢺳𣲷𤓓𤶸𤷪𥄫𦉘𦟌𦧲𦧺𧨾𨅝𨈇𨋢𨳊𨳍𨳒𩶘": true,
		" 𠜎𠜱　𠝹 ": true,
	},
	lineRuneLengths:  []float64{14, 0, 29, 14, 25, 62, 6, 6},
	lineTokenLengths: []float64{4, 0, 7, 4, 5, 1, 2, 2},
	foundKeywords: getKeywordmap(map[string]int{
		"key":       1,
		"words":     1,
		"important": 1,
		"𠜎𠜱":        2,
	}),
}

func insertMany(xs ...string) *hyperloglog.Sketch {
	s := hyperloglog.New()
	for _, x := range xs {
		s.Insert([]byte(x))
	}
	return s
}

var testInputSketch = insertMany("This is a line", "",
	"This is a line with key words",
	"This is a line",
	"This is an important line",
	"𠜎𠜱𠝹𠱓𠱸𠲖𠳏𠳕𠴕𠵼𠵿𠸎𠸏𠹷𠺝𠺢𠻗𠻹𠻺𠼭𠼮𠽌𠾴𠾼𠿪𡁜𡁯𡁵𡁶𡁻𡃁𡃉𡇙𢃇𢞵𢫕𢭃𢯊𢱑𢱕𢳂𢴈𢵌𢵧𢺳𣲷𤓓𤶸𤷪𥄫𦉘𦟌𦧲𦧺𧨾𨅝𨈇𨋢𨳊𨳍𨳒𩶘",
	" 𠜎𠜱　𠝹 ")

var approxRawStats = rawStats{
	approx:           true,
	numLines:         8,
	approxUnique:     testInputSketch,
	lineRuneLengths:  []float64{14, 0, 29, 14, 25, 62, 6, 6},
	lineTokenLengths: []float64{4, 0, 7, 4, 5, 1, 2, 2},
	foundKeywords: getKeywordmap(map[string]int{
		"key":       1,
		"words":     1,
		"important": 1,
		"𠜎𠜱":      2,
	}),
}

var rawStatsEqTests = []struct {
	name string
	a, b rawStats
	eq   bool
}{
	{"zero=zero", rawStats{}, rawStats{}, true},
	{"empty!=zero", emptyRawStats, rawStats{}, false},
	{"emptyApprox!=zero", emptyApproxRawStats, rawStats{}, false},
	{"exact=exact", testInputRawStats, testInputRawStats, true},
	{"approx=approx", approxRawStats, approxRawStats, true},
	{"approx!=exact", approxRawStats, testInputRawStats, false},
}

func TestRawStatsEqual(t *testing.T) {
	for _, test := range rawStatsEqTests {
		t.Run(test.name, func(t *testing.T) {
			if got := cmp.Equal(test.a, test.b); got != test.eq {
				t.Errorf("got %v, want %v", got, test.eq)
			}
		})
	}
}

type inputFile struct {
	file     string
	keywords map[string]int
	approx   bool
}

var inputTests = []struct {
	name string
	in   inputFile
	out  rawStats
}{
	{"bad file", inputFile{"notarealfile", nil, false}, rawStats{foundKeywords: getKeywordmap()}},
	{"exact", inputFile{"test_input.txt", getKeywordmap(), false}, testInputRawStats},
	{"approx", inputFile{"test_input.txt", getKeywordmap(), true}, approxRawStats},
}

func TestProcessInput(t *testing.T) {
	for _, test := range inputTests {
		t.Run(test.name, func(t *testing.T) {
			got := processInput([]string{test.in.file}, rawStats{approx: test.in.approx}, getEmptyKeymap, 4)
			if !cmp.Equal(got, test.out, cmp.AllowUnexported(rawStats{})) {
				t.Errorf("got %v, want %v", got, test.out)
			}
		})
	}
}

func BenchmarkProcessInputExact(b *testing.B) {
	b.ReportAllocs()
	for n := 0; n < b.N; n++ {
		processInput([]string{"disaster_tweets.txt", "hc_emails.txt", "disaster_tweets.txt", "hc_emails.txt"}, rawStats{}, getEmptyKeymap, 4)
	}
}

func BenchmarkProcessInputApprox(b *testing.B) {
	b.ReportAllocs()
	for n := 0; n < b.N; n++ {
		processInput([]string{"disaster_tweets.txt", "hc_emails.txt", "disaster_tweets.txt", "hc_emails.txt"}, rawStats{approx: true}, getEmptyKeymap, 4)
	}
}

var testInputStats = Stats{
	DupLines:  2,
	MedRunes:  14,
	StdRunes:  19.7556501863572,
	MedTokens: 3,
	StdTokens: 2.29518128757995,
	Keywords: []KeywordCount{
		{"important", 1},
		{"key", 1},
		{"words", 1},
		{"𠜎𠜱", 2},
	},
}

var appproxStats = Stats{
	approx:    true,
	DupLines:  2,
	MedRunes:  14,
	StdRunes:  19.7556501863572,
	MedTokens: 3,
	StdTokens: 2.29518128757995,
	Keywords: []KeywordCount{
		{"important", 1},
		{"key", 1},
		{"words", 1},
		{"𠜎𠜱", 2},
	},
}

var calcStatsTests = []struct {
	name string
	in   rawStats
	out  Stats
}{
	// {"empty", rawStats{}, Stats{}},
	{"exact", testInputRawStats, testInputStats},
	// {"approx", approxRawStats, appproxStats},
}

var epsilon = math.Nextafter(1, 2) - 1

var floatCmp = cmp.Comparer(func(x, y float64) bool {
	return math.Abs(y-x) < math.Max(0.000001*math.Max(math.Abs(x), math.Abs(y)), epsilon*8)
})

//var unexported = cmp.AllowUnexported(Stats{}, KeywordCount{})

func TestCalcStats(t *testing.T) {
	for _, test := range calcStatsTests {
		t.Run(test.name, func(t *testing.T) {
			got := calcStats(test.in)
			if !cmp.Equal(got, test.out, floatCmp) {
				t.Errorf("got %v, want %v", got, test.out)
			}
		})
	}
}

func (a Stats) Equal(b Stats) bool {
	if a.approx != b.approx {
		return false
	}
	if !a.approx {
		if a.DupLines != b.DupLines {
			return false
		}
	} else if !approxEqual(float64(a.DupLines), float64(b.DupLines)) {
		return false
	}
	return cmp.Equal(a.Keywords, b.Keywords) &&
		cmp.Equal(a.MedRunes, b.MedRunes, floatCmp) &&
		cmp.Equal(a.MedTokens, b.MedTokens, floatCmp) &&
		cmp.Equal(a.StdRunes, b.StdRunes, floatCmp) &&
		cmp.Equal(a.StdTokens, b.StdTokens, floatCmp)
}

var largeStats = Stats{
	DupLines:  202006,
	MedRunes:  46,
	StdRunes:  71.53446636883893,
	MedTokens: 7,
	StdTokens: 7.7435130327033335,
	Keywords: []KeywordCount{
		{"are", 12027},
		{"don't", 1442},
		{"even", 1816},
		{"important", 863},
		{"key", 743},
		{"know", 2905},
		{"really", 678},
		{"words", 270},
		{"you", 12835},
	},
}

var largeApproxStats = Stats{
	approx:    true,
	DupLines:  202006,
	MedRunes:  46,
	StdRunes:  71.53446636883893,
	MedTokens: 7,
	StdTokens: 7.7435130327033335,
	Keywords: []KeywordCount{
		{"are", 12027},
		{"don't", 1442},
		{"even", 1816},
		{"important", 863},
		{"key", 743},
		{"know", 2905},
		{"really", 678},
		{"words", 270},
		{"you", 12835},
	},
}

type inputFiles struct {
	files       []string
	keywordFile string
	approx      bool
}

var processFilesTests = []struct {
	name string
	in   inputFiles
	out  Stats
}{
	{"bad file", inputFiles{[]string{"notarealfile"}, "", false}, Stats{}},
	{"exact", inputFiles{[]string{"test_input.txt"}, "keywords.txt", false}, testInputStats},
	{"approx", inputFiles{[]string{"test_input.txt"}, "keywords.txt", true}, appproxStats},
	{"exact large", inputFiles{[]string{"hc_emails.txt"}, "keywords.txt", false}, largeStats},
	{"approx large", inputFiles{[]string{"hc_emails.txt"}, "keywords.txt", true}, largeApproxStats},
}

func TestProcessInputFiles(t *testing.T) {
	for _, test := range processFilesTests {
		t.Run(test.name, func(t *testing.T) {
			got := ProcessInputFiles(test.in.files, test.in.keywordFile, test.in.approx, 4)
			if !cmp.Equal(got, test.out, floatCmp) {
				t.Errorf("got %v, want %v", got, test.out)
			}
		})
	}
}
