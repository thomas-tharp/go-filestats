package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"encoding/csv"

	"github.com/odin243/go-filestats"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(),
			`Usage: %s [OPTION]... [FILE]...
Calculates and outputs character and line statistics for the given FILEs
`, os.Args[0])
		flag.PrintDefaults()
	}
	keyFilePtr := flag.String("k", "", "A file containing keywords, with one keyword per line. If not provided, keyword statistics will not be calculated.")
	outFilePtr := flag.String("o", "", "The output file. If not provided, output will be sent to stdout.")
	approxPtr := flag.Bool("a", false, "If supplied, an approximation will be made of the number of duplicate lines, rather than an exact count. This will dramatically lower the memory required.")
	parPtr := flag.Int("p", 1, "The degree of parallel processing that will be performed.")
	flag.Parse()

	//Process the output file first, so we don't bother reading the input files if there's an error
	var o io.Writer
	var err error
	if *outFilePtr == "" {
		o = os.Stdout
	} else {
		o, err = os.Create(*outFilePtr)
		checkWrite(err)
	}

	inputPaths := flag.Args()

	stats := filestats.ProcessInputFiles(inputPaths, *keyFilePtr, *approxPtr, *parPtr)

	w := csv.NewWriter(o)
	w.Comma = '\t'

	var records [][]string
	records = append(records,
		[]string{
			"num dupes",
			fmt.Sprintf("%v", stats.DupLines),
		}, []string{
			"med length",
			fmt.Sprintf("%v", stats.MedRunes),
		}, []string{
			"std length",
			fmt.Sprintf("%v", stats.StdRunes),
		}, []string{
			"med tokens",
			fmt.Sprintf("%v", stats.MedTokens),
		}, []string{
			"std tokens",
			fmt.Sprintf("%v", stats.StdTokens),
		})
	for _, k := range stats.Keywords {
		records = append(records, []string{k.Keyword, fmt.Sprintf("%v", k.Count)})
	}

	err = w.WriteAll(records)
	checkWrite(err)
}

func checkWrite(err error) {
	if err != nil {
		log.Printf("filestats: error writing output file: %v", err)
		panic(err)
	}
}
