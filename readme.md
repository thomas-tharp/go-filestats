# filestats [![CircleCI](https://circleci.com/gh/odin243/go-filestats.svg?style=svg)](https://circleci.com/gh/odin243/go-filestats) [![GoDoc](https://godoc.org/github.com/odin243/go-filestats?status.svg)](https://godoc.org/github.com/odin243/go-filestats) [![Go Report Card](https://goreportcard.com/badge/github.com/odin243/go-filestats)](https://goreportcard.com/report/github.com/odin243/go-filestats)

A Go program for calculating basic statistics from multiline unicode text files. Statistics collected are:
* median and standard deviation of line lengths (in unicode characters),
* median and standard deviation of number of words per line (seperated by any unicode whitespace),
* total number of duplicate lines found (two identical lines will count as 1 duplicate, three identical lines counts as 2 duplicates, etc), and
* total number of lines found containing each given keyword (keyword processing is optional and requires an additional input file specifying the keywords).

## Getting Started

The application can be run via the docker-compose file, i.e. `docker-compose up`
. By default, this calculates statistics, with parallelism degree set to 4, on the two included data files, hc_emails.txt and disaster_tweets.txt, using the keywords in keywords.txt, and outputs to stdout.

You can override any of those options by changing the parameters passed to CMD in the Dockerfile, or by adding a "command" to the app service in the docker-compose file.

You can also build the solution locally (after installing Go) by running `go build` in the filestats-app directory, and then run the resulting `filestats-app.exe` as described below.

```
Usage: filestats-app.exe [OPTION]... [FILE]...
Calculates and outputs character and line statistics for the given FILEs
  -a    If supplied, an approximation will be made of the number of duplicate lines, rather than an exact count. This will dramatically lower the memory required.
  -k string
        A file containing keywords, with one keyword per line. If not provided, keyword statistics will not be calculated.
  -o string
        The output file. If not provided, output will be sent to stdout.
  -p int
        The degree of parallel processing that will be performed. (default 1)
```

## Running the tests

Functionality tests can be run with `go test` and performance tests can be run with `go test -bench=.`, both from the project root directory. See https://golang.org/cmd/go/#hdr-Test_packages for more details.

## Performance Characteristics

Input files are processed concurrently, if a degree of parallelism greater than 1 is specified via the '-p' flag. N goroutines are created to read files (limited to the total number of input files), and the lines of each input file are handed off to N goroutines, where N is the degree of parallelism.

File processing is done using buffered reads, so the app can process input files larger than the amount of memory available to it. Memory consumption is highly dependent on the '-a' flag  though: if not specified, then an exact count of duplicate lines will require that all unique lines found be kept in memory while the app is running. This creates a memory footprint on the order of the size of the input data for inputs with few duplicate lines. An exact counting of duplicates is only feasible with very large input if there are many duplicate lines (since only the unique lines are stored in memory.) If the '-a' flag is set, a HyperLogLog structure is used to estimate the number of unique lines. While this requires a (small) static amount of memory, it can result in a high error percentage for files with very few duplicates, since the accuracy of the HyperLogLog algorithm is expressed as a percentage of the number of unique items. A few duplicates among a large number of total items cannot be accurately estimated with HyperLogLog.

The largest cpu bottlnecks at this point are the tokenization of each line (represented by `filestats.fields` in the list below), and the overall number of map reads and writes.
For example, testing on a mobile i5-5300, consider the below benchmark results:

```
$ go test -run=XXX -bench=. -benchtime=10s -cpuprofile=cpu.prof
goos: windows
goarch: amd64
pkg: github.com/odin243/go-filestats
BenchmarkProcessInputExact-4                  20         941252285 ns/op        205010732 B/op    816017 allocs/op
BenchmarkProcessInputApprox-4                 20         506249985 ns/op        173564744 B/op    795765 allocs/op
PASS
ok      github.com/odin243/go-filestats 31.288s
$ go tool pprof go-filestats.test.exe cpu.prof
File: go-filestats.test.exe
Type: cpu
Duration: 30.68s, Total samples = 1.74mins (339.51%)
Entering interactive mode (type "help" for commands, "o" for options)
(pprof) top
Showing nodes accounting for 69.55s, 66.77% of 104.17s total
Dropped 219 nodes (cum <= 0.52s)
Showing top 10 nodes out of 75
      flat  flat%   sum%        cum   cum%
    17.28s 16.59% 16.59%     19.44s 18.66%  github.com/odin243/go-filestats.fields
    10.19s  9.78% 26.37%        16s 15.36%  runtime.mapaccess2_faststr
     8.63s  8.28% 34.65%      8.63s  8.28%  runtime.aeshashbody
     6.96s  6.68% 41.34%      6.96s  6.68%  runtime.stdcall2
     6.94s  6.66% 48.00%      6.96s  6.68%  runtime.osyield
     5.68s  5.45% 53.45%      5.69s  5.46%  runtime.cgocall
     4.34s  4.17% 57.62%      4.34s  4.17%  unicode/utf8.RuneCount
     4.13s  3.96% 61.58%     12.02s 11.54%  runtime.mapassign_faststr
     2.94s  2.82% 64.40%     14.94s 14.34%  runtime.lock
     2.46s  2.36% 66.77%     19.56s 18.78%  github.com/odin243/go-filestats.findKeywords
```
The go-filestats.fields function is responsible for the tokenization. It's an optimized version of the standard library bytes.Fields function, modified to re-use its storage buffer when possible. 
The map reads (runtime.mapaccess2_faststr) mainly come from the keyword lookups on each line, while the map writes (runtime.mapassign_faststr are divided between counting keywords and aggregating totals from each goroutine.

While the median and standard deviation calculations have not shown up as bottlenecks in my test, the current implementation could prove challening for input data with a very large number of lines. In order to calculate exact medians, for each line two integers are being stored (number of characters and number of tokens), for a total of 8 bytes. This represents roughly 10MB of storage for every one million lines processed (1GB for every 100m lines). This could be improved, by storing these counts in narrower fields, and using an overflow buffer if lines are encountered whose lenghts don't fit into the smaller field. However, at some point the size of this storage may be an issue if enough lines are processed. In that case, an approximation would need to be made using some sort of binning, or another online estimation algorithm for the median.

Note also that the implementation assumes that the keyword file is known to be significantly smaller than the input data. If that were not the case, then initial loading of the keywords themselves into a map may be problematic. If the keyword file was too large to fit into memory, for example, it may be necessary to create an intermediate lookup table, perhaps via a perfect hash algorithm, and use that to map to the actual keyword dictionary stored on disk. Seeing as how this would add disk IO into the current hotpath of the application, it would certainly have a severe negative impact on the running time of the application.

## Test Files and Data Attribution
The tests included process two input files, described below.
* hc_emails.txt
    * 382,921 lines, 25,601,385 characters
    * [Hilary Clinton Emails](https://www.kaggle.com/kaggle/hillary-clinton-emails/home)
    * Released Under [CC0: Public Domain](https://creativecommons.org/publicdomain/zero/1.0/)
* disaster_tweets.txt
    * 12,257 lines, 1,114,553 characters
    * [Disasters on social media](https://www.figure-eight.com/data-for-everyone/)
    * Released under [Creative Commons Attribution 4.0 International License](http://creativecommons.org/licenses/by/4.0/)
    * The "text" column was extracted from the original CSV file

## License
https://opensource.org/licenses/MIT
