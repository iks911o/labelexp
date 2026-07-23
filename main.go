package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "labelexp: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("labelexp", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "-", "csv destination, - writes to stdout")
	labels := fs.String("label", "", "comma separated label filter")
	minConfidence := fs.Float64("min-confidence", 0, "drop rows below this score (0 keeps everything)")
	summary := fs.Bool("summary", false, "print label counts to stderr")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: labelexp data.jsonl --out review.csv")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return fmt.Errorf("expected exactly one jsonl input")
	}
	input, err := os.Open(fs.Arg(0))
	if err != nil {
		return err
	}
	defer input.Close()

	records, err := ParseJSONL(input)
	if err != nil {
		return err
	}
	records = Filter(records, splitLabels(*labels), *minConfidence)
	if len(records) == 0 {
		return fmt.Errorf("no records matched the filters")
	}
	SortRecords(records)

	dest := stdout
	if *out != "-" {
		file, err := os.Create(*out)
		if err != nil {
			return err
		}
		defer file.Close()
		dest = file
	}
	if err := WriteCSV(dest, records); err != nil {
		return err
	}
	if *summary {
		for _, bucket := range CountLabels(records) {
			fmt.Fprintf(stderr, "%-24s %d\n", bucket.Label, bucket.Count)
		}
	}
	return nil
}

func splitLabels(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
