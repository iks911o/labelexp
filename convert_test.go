package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseJSONL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		label   string
		wantErr string
	}{
		{
			name:  "two records",
			input: "{\"id\":\"a\",\"text\":\"hello\",\"label\":\"Spam\"}\n{\"id\":\"b\",\"text\":\"bye\",\"label\":\"ham\"}\n",
			want:  2,
			label: "spam",
		},
		{
			name:  "blank lines and comments skipped",
			input: "\n# export batch 7\n{\"id\":\"a\",\"text\":\"hello\",\"label\":\"ham\"}\n\n",
			want:  1,
			label: "ham",
		},
		{
			name:    "missing id",
			input:   "{\"text\":\"hello\",\"label\":\"ham\"}\n",
			wantErr: "line 1: missing id",
		},
		{
			name:    "bad confidence",
			input:   "{\"id\":\"a\",\"text\":\"hello\",\"label\":\"ham\",\"confidence\":1.4}\n",
			wantErr: "outside 0..1",
		},
		{
			name:    "broken json",
			input:   "{\"id\":\n",
			wantErr: "line 1:",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records, err := ParseJSONL(strings.NewReader(tc.input))
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("got error %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(records) != tc.want {
				t.Fatalf("got %d records, want %d", len(records), tc.want)
			}
			if records[0].Label != tc.label {
				t.Errorf("label = %q, want %q", records[0].Label, tc.label)
			}
		})
	}
}

func TestNormalizeLabel(t *testing.T) {
	tests := []struct {
		in   string
		want string
		fail bool
	}{
		{"Billing Question", "billing-question", false},
		{"  spam  ", "spam", false},
		{"", "", true},
		{"   ", "", true},
	}
	for _, tc := range tests {
		got, err := NormalizeLabel(tc.in)
		if tc.fail {
			if err == nil {
				t.Errorf("NormalizeLabel(%q) expected error", tc.in)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("NormalizeLabel(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}
}

func TestFilter(t *testing.T) {
	half := 0.5
	low := 0.2
	records := []Record{
		{ID: "a", Label: "spam", Confidence: &half},
		{ID: "b", Label: "ham", Confidence: &low},
		{ID: "c", Label: "ham"},
	}
	tests := []struct {
		name   string
		labels []string
		min    float64
		want   []string
	}{
		{"no filters", nil, 0, []string{"a", "b", "c"}},
		{"label filter", []string{"Ham"}, 0, []string{"b", "c"}},
		{"confidence floor", nil, 0.5, []string{"a"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Filter(records, tc.labels, tc.min)
			ids := make([]string, len(got))
			for i, rec := range got {
				ids[i] = rec.ID
			}
			if strings.Join(ids, ",") != strings.Join(tc.want, ",") {
				t.Errorf("ids = %v, want %v", ids, tc.want)
			}
		})
	}
}

func TestWriteCSV(t *testing.T) {
	conf := 0.9
	var buf bytes.Buffer
	records := []Record{{ID: "a", Label: "spam", Text: "two\nlines", Confidence: &conf, Tags: []string{"x", "y"}}}
	if err := WriteCSV(&buf, records); err != nil {
		t.Fatalf("WriteCSV: %v", err)
	}
	want := "id,label,text,confidence,tags\na,spam,two lines,0.900,x|y\n"
	if buf.String() != want {
		t.Errorf("csv = %q, want %q", buf.String(), want)
	}
}

func TestCountLabels(t *testing.T) {
	counts := CountLabels([]Record{{Label: "ham"}, {Label: "spam"}, {Label: "spam"}})
	if len(counts) != 2 || counts[0].Label != "spam" || counts[0].Count != 2 {
		t.Fatalf("unexpected counts: %+v", counts)
	}
}
