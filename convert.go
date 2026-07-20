package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Record is one labeled line from the source JSONL file.
type Record struct {
	ID         string   `json:"id"`
	Text       string   `json:"text"`
	Label      string   `json:"label"`
	Confidence *float64 `json:"confidence,omitempty"`
	Tags       []string `json:"tags,omitempty"`
}

// ParseError pins a decode failure to the offending line.
type ParseError struct {
	Line int
	Err  error
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d: %v", e.Line, e.Err)
}

func (e *ParseError) Unwrap() error { return e.Err }

// NormalizeLabel lowercases a label and joins inner whitespace with dashes.
func NormalizeLabel(raw string) (string, error) {
	fields := strings.Fields(strings.ToLower(raw))
	if len(fields) == 0 {
		return "", fmt.Errorf("label is empty")
	}
	return strings.Join(fields, "-"), nil
}

// Validate cleans a record in place and rejects rows a reviewer cannot use.
func (r *Record) Validate() error {
	r.ID = strings.TrimSpace(r.ID)
	if r.ID == "" {
		return fmt.Errorf("missing id")
	}
	r.Text = strings.TrimSpace(r.Text)
	if r.Text == "" {
		return fmt.Errorf("record %s has no text", r.ID)
	}
	label, err := NormalizeLabel(r.Label)
	if err != nil {
		return fmt.Errorf("record %s: %w", r.ID, err)
	}
	r.Label = label
	if r.Confidence != nil && (*r.Confidence < 0 || *r.Confidence > 1) {
		return fmt.Errorf("record %s: confidence %v outside 0..1", r.ID, *r.Confidence)
	}
	return nil
}

// ParseJSONL reads one record per line, skipping blanks and # comments.
func ParseJSONL(src io.Reader) ([]Record, error) {
	scanner := bufio.NewScanner(src)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	var out []Record
	line := 0
	for scanner.Scan() {
		line++
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		var rec Record
		if err := json.Unmarshal([]byte(raw), &rec); err != nil {
			return nil, &ParseError{Line: line, Err: err}
		}
		if err := rec.Validate(); err != nil {
			return nil, &ParseError{Line: line, Err: err}
		}
		out = append(out, rec)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// Filter keeps records matching the label set and the confidence floor.
func Filter(records []Record, labels []string, minConfidence float64) []Record {
	wanted := make(map[string]bool, len(labels))
	for _, l := range labels {
		if normalized, err := NormalizeLabel(l); err == nil {
			wanted[normalized] = true
		}
	}
	kept := make([]Record, 0, len(records))
	for _, rec := range records {
		if len(wanted) > 0 && !wanted[rec.Label] {
			continue
		}
		if minConfidence > 0 {
			if rec.Confidence == nil || *rec.Confidence < minConfidence {
				continue
			}
		}
		kept = append(kept, rec)
	}
	return kept
}

// SortRecords orders rows by label then id so repeated exports diff cleanly.
func SortRecords(records []Record) {
	sort.SliceStable(records, func(i, j int) bool {
		if records[i].Label != records[j].Label {
			return records[i].Label < records[j].Label
		}
		return records[i].ID < records[j].ID
	})
}

// LabelCount is one bucket of the summary printed after an export.
type LabelCount struct {
	Label string
	Count int
}

// CountLabels returns label counts ordered by size then name.
func CountLabels(records []Record) []LabelCount {
	counts := make(map[string]int)
	for _, rec := range records {
		counts[rec.Label]++
	}
	out := make([]LabelCount, 0, len(counts))
	for label, count := range counts {
		out = append(out, LabelCount{Label: label, Count: count})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Label < out[j].Label
	})
	return out
}

// WriteCSV emits the compact review table: id,label,text,confidence,tags.
func WriteCSV(dst io.Writer, records []Record) error {
	w := csv.NewWriter(dst)
	if err := w.Write([]string{"id", "label", "text", "confidence", "tags"}); err != nil {
		return err
	}
	for _, rec := range records {
		confidence := ""
		if rec.Confidence != nil {
			confidence = strconv.FormatFloat(*rec.Confidence, 'f', 3, 64)
		}
		row := []string{
			rec.ID,
			rec.Label,
			flatten(rec.Text),
			confidence,
			strings.Join(rec.Tags, "|"),
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

func flatten(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
