package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/RaquerLabs/angry-reviewr-cli/internal/review"
)

func main() {
	english := flag.String("english", "american", "spelling standard: american or british")
	asJSON := flag.Bool("json", false, "print the results as a JSON array")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: angrev [flags] <text or file>")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "no input given; pass text or a file path")
		os.Exit(1)
	}

	input := strings.Join(flag.Args(), " ")
	text, err := readInput(input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	lines := splitLines(text)
	results := review.Review(lines, *english)
	if len(results) == 0 {
		return
	}

	if *asJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetEscapeHTML(false)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(results); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	for _, result := range results {
		fmt.Println(result)
	}
}

// readInput reads the input as a file when the path exists, otherwise as text.
func readInput(input string) (string, error) {
	info, err := os.Stat(input)
	isExistingFile := err == nil && !info.IsDir()
	if !isExistingFile {
		return input, nil
	}
	data, err := os.ReadFile(input)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func splitLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.Split(text, "\n")
}
