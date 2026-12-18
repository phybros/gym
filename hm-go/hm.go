package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/spf13/pflag"
)

func main() {
	byteMode := pflag.BoolP("bytes", "c", false, "count bytes in the file")
	charMode := pflag.BoolP("chars", "m", false, "count characters in the file")
	lineMode := pflag.BoolP("lines", "l", false, "count lines in the file")
	wordMode := pflag.BoolP("words", "w", false, "count words in the file")
	pflag.Parse()

	// default setup if nothing is passed
	if !*byteMode && !*charMode && !*lineMode && !*wordMode {
		*byteMode = true
		*charMode = false
		*lineMode = true
		*wordMode = true
	}

	// figure out what file we're working with, or stdin
	var r io.Reader
	var fileName string
	if pflag.NArg() == 0 {
		r = os.Stdin
	} else if pflag.NArg() == 1 {
		fileName = pflag.Arg(0)
		if fileName == "-" {
			r = os.Stdin
		} else {
			f, err := os.Open(fileName)
			if err != nil {
				log.Fatalf("Error opening file: %v", err)
			}
			r = f
		}
	}

	// read the file
	contents, err := io.ReadAll(r)
	if err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	if *lineMode {
		fmt.Printf("%d", bytes.Count(contents, []byte{'\n'}))
	}

	if *wordMode {
		fmt.Printf(" %d", bytes.Count(contents, []byte{' '}))
	}

	if *byteMode {
		fmt.Printf(" %d", len(contents))
	}

	if *charMode {
		fmt.Printf(" %d", len(string(contents)))
	}

	if r == os.Stdin {
		fmt.Println()
	} else {
		fmt.Printf(" %s\n", fileName)
	}
}
