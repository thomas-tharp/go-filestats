package filestats

import (
	"math"
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"
)

var parsedKeywords = map[string]bool{
	"key":       true,
	"words":     true,
	"are":       true,
	"really":    true,
	"important": true,
	"you":       true,
	"don't":     true,
	"even":      true,
	"know":      true,
}

var parseKeywordTests = []struct {
	in  string
	out map[string]bool
}{
	{"notarealfile", nil},
	{"keywords.txt", parsedKeywords},
}

func TestParseKeywords(t *testing.T) {
	for _, test := range parseKeywordTests {
		t.Run(test.in, func(t *testing.T) {
			got := parseKeywords(test.in)
			if !reflect.DeepEqual(got, test.out) {
				t.Errorf("got %v, want %v", got, test.out)
			}
		})
	}
}

var tokenTests = []struct {
	in  string
	out int
}{
	{"", 0},
	{" ", 0},
	{"\t", 0},
	{"hello", 1},
	{"hello there", 2},
	{" hello there ", 2},
	{"this is a really long sentence.and this is another one", 10},
}

func TestCountTokens(t *testing.T) {
	for _, test := range tokenTests {
		t.Run(test.in, func(t *testing.T) {
			if got := getTokens(test.in); len(got) != test.out {
				t.Errorf("got %v, want %v", got, test.out)
			}
		})
	}
}

var findKeywordTests = []struct {
	in  string
	out map[string]bool
}{
	{"This is a line", map[string]bool{}},
	{"", map[string]bool{}},
	{"This is a line with key words", map[string]bool{"key": true, "words": true}},
	{"This is an important line", map[string]bool{"important": true}},
}

func TestFindKeywords(t *testing.T) {
	for _, test := range findKeywordTests {
		t.Run(test.in, func(t *testing.T) {
			if got := findKeywords(getTokens(test.in), parsedKeywords); !reflect.DeepEqual(got, test.out) {
				t.Errorf("got %v, want %v", got, test.out)
			}
		})
	}
}

var testInputRawStats = rawStats{
	numLines: 5,
	uniqueLines: map[string]bool{
		"This is a line": true,
		"":               true,
		"This is a line with key words": true,
		"This is an important line":     true,
	},
	lineRuneLengths:  []float64{14, 0, 29, 14, 25},
	lineTokenLengths: []float64{4, 0, 7, 4, 5},
	foundKeywords: map[string]int{
		"key":       1,
		"words":     1,
		"important": 1,
	},
}

var inputTests = []struct {
	in  string
	out rawStats
}{
	{"notarealfile", rawStats{}},
	{"test_input.txt", testInputRawStats},
}

func TestProcessInput(t *testing.T) {
	for _, test := range inputTests {
		t.Run(test.in, func(t *testing.T) {
			got := processInput(test.in, parsedKeywords, rawStats{})
			if !reflect.DeepEqual(got, test.out) {
				t.Errorf("got %v, want %v", got, test.out)
			}
		})
	}
}

func BenchmarkProcessInput(b *testing.B) {
	for n := 0; n < b.N; n++ {
		processInput("disaster_tweets.txt", parsedKeywords, rawStats{})
		processInput("hc_emails.txt", parsedKeywords, rawStats{})
	}
}

var calcStatsTests = []struct {
	in  rawStats
	out Stats
}{
	{rawStats{}, Stats{}},
	{testInputRawStats, Stats{
		DupLines:  1,
		MedRunes:  14,
		StdRunes:  11.3269589917153,
		MedTokens: 4,
		StdTokens: 2.54950975679639,
		Keywords: []KeywordCount{
			{"important", 1},
			{"key", 1},
			{"words", 1},
		},
	}},
}

var epsilon = math.Nextafter(1, 2) - 1

var floatCmp = cmp.Comparer(func(x, y float64) bool {
	return math.Abs(y-x) < math.Max(0.000001*math.Max(math.Abs(x), math.Abs(y)), epsilon*8)
})

var unexported = cmp.AllowUnexported(Stats{}, KeywordCount{})

func TestCalcStats(t *testing.T) {
	for _, test := range calcStatsTests {
		got := calcStats(test.in)
		if !cmp.Equal(got, test.out, floatCmp, unexported) {
			t.Errorf("got %v, want %v", got, test.out)
		}
	}
}
