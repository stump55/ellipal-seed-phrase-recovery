package core

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode"
)

// MnemonicLengths lists the word counts defined by BIP39.
var MnemonicLengths = []int{12, 15, 18, 21, 24}

// ParseError describes a malformed mnemonic candidate.
type ParseError struct {
	Line   int
	Reason string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Reason)
}

// Parser normalises raw backup text into candidate seed phrases.
type Parser struct {
	Separator string
	Lowercase bool
}

// NewParser returns a parser configured for whitespace separated phrases.
func NewParser() *Parser {
	return &Parser{Separator: " ", Lowercase: true}
}

// Normalize cleans a single candidate phrase.
func (p *Parser) Normalize(raw string) string {
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			return r
		}
		return ' '
	}, raw)
	fields := strings.Fields(cleaned)
	if p.Lowercase {
		for i := range fields {
			fields[i] = strings.ToLower(fields[i])
		}
	}
	sep := p.Separator
	if sep == "" {
		sep = " "
	}
	return strings.Join(fields, sep)
}

// Words splits a normalized phrase into its individual words.
func (p *Parser) Words(phrase string) []string {
	return strings.Fields(p.Normalize(phrase))
}

// ParseLine converts one raw line into a candidate phrase and validates its shape.
func (p *Parser) ParseLine(line string, number int) (string, error) {
	phrase := p.Normalize(line)
	if phrase == "" {
		return "", nil
	}
	words := strings.Fields(phrase)
	if !validLength(len(words)) {
		return "", &ParseError{Line: number, Reason: fmt.Sprintf("unexpected word count %d", len(words))}
	}
	return phrase, nil
}

// ParseReader reads all candidate phrases from a reader, skipping blank lines.
func (p *Parser) ParseReader(r *bufio.Scanner) ([]string, []error) {
	var phrases []string
	var problems []error
	line := 0
	for r.Scan() {
		line++
		phrase, err := p.ParseLine(r.Text(), line)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		if phrase != "" {
			phrases = append(phrases, phrase)
		}
	}
	if err := r.Err(); err != nil {
		problems = append(problems, err)
	}
	return phrases, problems
}

// ParseFile loads candidate phrases from a backup text file.
func (p *Parser) ParseFile(path string) ([]string, []error, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	phrases, problems := p.ParseReader(scanner)
	return phrases, problems, nil
}

// ValidateFormat checks the structural BIP39 properties of a phrase.
func ValidateFormat(phrase string) error {
	words := strings.Fields(phrase)
	if len(words) == 0 {
		return errors.New("empty phrase")
	}
	if !validLength(len(words)) {
		return fmt.Errorf("word count %d is not a valid BIP39 length", len(words))
	}
	seen := make(map[string]struct{}, len(words))
	for _, w := range words {
		if len(w) < 3 || len(w) > 8 {
			return fmt.Errorf("word %q has an implausible length", w)
		}
		if _, dup := seen[w]; dup {
			return fmt.Errorf("duplicate word %q", w)
		}
		seen[w] = struct{}{}
	}
	return nil
}

func validLength(n int) bool {
	for _, l := range MnemonicLengths {
		if l == n {
			return true
		}
	}
	return false
}
