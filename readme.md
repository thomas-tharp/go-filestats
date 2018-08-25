# filestats

A Go program for calculating basic statistics from multiline unicode text files. Statistics collected are:
* median and standard deviation of line lengths (in unicode characters),
* median and standard deviation of number of words per line (seperated by any unicode whitespace),
* total number of duplicate lines found (two identical lines will count as 1 duplicate, three identical lines counts as 2 duplicates, etc), and
* total number of lines found containing each given keyword (keyword processing is optional and requires an additional input file specifying the keywords).

## Getting Started

*A docker compse file will be available soon*

## Running the tests

Functionality tests can be run with `go test` and performance tests can be run with `go test -bench=.`. See https://golang.org/cmd/go/#hdr-Test_packages for more details.

## Performance and future work

Current implementation process input files sequentially, in a single thread. The largest cpu bottlneck is currently the tokenization of each line (due to the allocation of a slice for each token).
For example, testing on a mobile i5-5300, running the tests with:

```go test -bench=. -benchtime=60s -cpuprofile=cpu.prof -memprofile=mem.prof```

Examining the cpu profile shows that almost a quarter of the CPU time is taken by the `strings.Fields` calls (which are responsible for tokenizing the lines):
```
$ go tool pprof filestats.test.exe cpu.prof
File: filestats.test.exe
Type: cpu
Time: Aug 27, 2018 at 12:31pm (AKDT)
Duration: 1.07mins, Total samples = 1.23mins (115.07%)
Entering interactive mode (type "help" for commands, "o" for options)
(pprof) top
Showing nodes accounting for 54.36s, 73.92% of 73.54s total
Dropped 144 nodes (cum <= 0.37s)
Showing top 10 nodes out of 72
      flat  flat%   sum%        cum   cum%
    11.64s 15.83% 15.83%     17.89s 24.33%  strings.Fields
     8.95s 12.17% 28.00%     12.88s 17.51%  runtime.mapaccess2_faststr
     6.50s  8.84% 36.84%      6.50s  8.84%  runtime.aeshashbody
     5.51s  7.49% 44.33%      9.46s 12.86%  runtime.mallocgc
     4.29s  5.83% 50.16%      4.29s  5.83%  runtime.heapBitsForObject
     4.28s  5.82% 55.98%      9.88s 13.43%  runtime.mapassign_faststr
     4.16s  5.66% 61.64%      4.19s  5.70%  runtime.cgocall
     3.73s  5.07% 66.71%      9.79s 13.31%  runtime.scanobject
     3.05s  4.15% 70.86%      3.05s  4.15%  runtime.heapBitsSetType
     2.25s  3.06% 73.92%      2.25s  3.06%  runtime.greyobject
```
## Test Files and Data Attribution
The tests included process two input files, described below
* hc_emails.txt
    * 382,921 lines, 25,601,385 characters
    * [Hilary Clinton Emails](https://www.kaggle.com/kaggle/hillary-clinton-emails/home)
    * Released Under [CC0: Public Domain](https://creativecommons.org/publicdomain/zero/1.0/)
* disaster_tweets.txt
    * 12,257 lines, 1,114,553 characters
    * [Disasters on social media](https://www.figure-eight.com/data-for-everyone/)
    * Released under [Creative Commons Attribution 4.0 International License](http://creativecommons.org/licenses/by/4.0/)
    * The "text" column was extracted from the original CSV file