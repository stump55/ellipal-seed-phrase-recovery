package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"

	"github.com/stump55/ellipal-seed-phrase-recovery/internal/core"
)

const version = "v1.0.0"

func main() {
	input := flag.String("input", "", "path to a text file with one seed phrase per line")
	outPath := flag.String("out", "", "optional path for the report")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("ellipal-seed", version)
		return
	}

	runner := core.NewRunner()
	var summary core.Summary
	var problems []error

	if *input != "" {
		phrases, parseProblems, err := runner.Parser.ParseFile(*input)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		problems = parseProblems
		summary = runner.Scan(phrases)
	} else {
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		summary, problems = runner.ScanReader(scanner)
	}

	for _, p := range problems {
		fmt.Fprintf(os.Stderr, "warning: %v\n", p)
	}

	writer := os.Stdout
	if *outPath != "" {
		f, err := os.Create(*outPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		writer = f
	}

	if err := runner.WriteReport(writer, summary); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
