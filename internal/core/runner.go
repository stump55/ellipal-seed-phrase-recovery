package core

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Result captures the outcome of scanning one candidate phrase.
type Result struct {
	Phrase    string
	Words     int
	Valid     bool
	Duplicate bool
	Reason    string
}

// Summary aggregates a batch scan.
type Summary struct {
	Total     int
	Valid     int
	Invalid   int
	Duplicate int
	Results   []Result
}

// Runner performs offline batch validation of seed phrase backups.
type Runner struct {
	Parser *Parser
}

// NewRunner builds a runner with a default parser.
func NewRunner() *Runner {
	return &Runner{Parser: NewParser()}
}

// Scan validates each phrase, flagging duplicates against earlier entries.
func (r *Runner) Scan(phrases []string) Summary {
	var sum Summary
	seen := make(map[string]struct{}, len(phrases))
	for _, raw := range phrases {
		phrase := r.Parser.Normalize(raw)
		if phrase == "" {
			continue
		}
		res := Result{Phrase: phrase, Words: len(strings.Fields(phrase))}
		if _, dup := seen[phrase]; dup {
			res.Duplicate = true
			res.Reason = "duplicate candidate"
			sum.Duplicate++
		} else {
			seen[phrase] = struct{}{}
			if err := ValidateFormat(phrase); err != nil {
				res.Reason = err.Error()
			} else {
				res.Valid = true
				sum.Valid++
			}
		}
		if !res.Valid && !res.Duplicate {
			sum.Invalid++
		}
		sum.Total++
		sum.Results = append(sum.Results, res)
	}
	return sum
}

// ScanReader reads phrases from a scanner and scans them in order.
func (r *Runner) ScanReader(scanner *bufio.Scanner) (Summary, []error) {
	phrases, problems := r.Parser.ParseReader(scanner)
	return r.Scan(phrases), problems
}

// WriteReport renders a deterministic human readable report.
func (r *Runner) WriteReport(w io.Writer, sum Summary) error {
	bw := bufio.NewWriter(w)
	defer bw.Flush()
	if _, err := fmt.Fprintf(bw, "scanned=%d valid=%d invalid=%d duplicate=%d\n", sum.Total, sum.Valid, sum.Invalid, sum.Duplicate); err != nil {
		return err
	}
	for i, res := range sum.Results {
		status := "ok"
		if res.Duplicate {
			status = "duplicate"
		} else if !res.Valid {
			status = "invalid"
		}
		if _, err := fmt.Fprintf(bw, "%d\t%s\twords=%d\t%s", i+1, status, res.Words, res.Phrase); err != nil {
			return err
		}
		if res.Reason != "" {
			if _, err := fmt.Fprintf(bw, "\treason=%s", res.Reason); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(bw); err != nil {
			return err
		}
	}
	return nil
}

// SortedValid returns the unique valid phrases in lexical order.
func (s Summary) SortedValid() []string {
	out := make([]string, 0, s.Valid)
	for _, res := range s.Results {
		if res.Valid {
			out = append(out, res.Phrase)
		}
	}
	sort.Strings(out)
	return out
}
