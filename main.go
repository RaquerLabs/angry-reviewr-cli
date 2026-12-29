package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"angrev/internal/review"
)

func main() {
	english := flag.String("english", "american", "spelling standard: american or british")
	file := flag.String("file", "", "read the text from a file instead of arguments")
	asJSON := flag.Bool("json", false, "print the results as a JSON array")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: angrev [flags] \"text to review\"")
		flag.PrintDefaults()
	}
	flag.Parse()

	text, err := readText(*file, flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	lines := splitLines(text)
	results := review.Review(lines, *english)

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

func readText(file string, args []string) (string, error) {
	if file != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}
	if len(args) == 0 {
		return "", fmt.Errorf("no text given; pass text as an argument or use -file")
	}
	return strings.Join(args, " "), nil
}

func splitLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.Split(text, "\n")
}
