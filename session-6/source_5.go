package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	var sumLc, sumWc, sumCc int

	flag := os.Args[1]
	var files []string

	if flag == "-c" || flag == "-w" || flag == "-l" {
		files = os.Args[2:]
	} else {
		files = os.Args[1:]
	}

	for _, fname := range files {
		var lc, wc, cc int

		file, err := os.Open(fname)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			s := scanner.Text()

			wc += len(strings.Fields(s))
			cc += len(s)
			lc++
		}

		switch flag {
		case "-c":
			fmt.Printf(" %7d %s\n", cc, fname)
		case "-w":
			fmt.Printf(" %7d %s\n", wc, fname)
		case "-l":
			fmt.Printf(" %7d %s\n", lc, fname)
		default:
			fmt.Printf(" %7d %7d %7d %s\n", lc, wc, cc, fname)
		}

		file.Close()
		sumLc += lc
		sumWc += wc
		sumCc += cc
	}

	if len(files) > 1 {
		switch flag {
		case "-c":
			fmt.Printf(" %7d total\n", sumCc)
		case "-w":
			fmt.Printf(" %7d total\n", sumWc)
		case "-l":
			fmt.Printf(" %7d total\n", sumLc)
		default:
			fmt.Printf(" %7d %7d %7d total\n", sumLc, sumWc, sumCc)
		}
	}
}
