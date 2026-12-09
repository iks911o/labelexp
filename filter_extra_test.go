package main

import "testing"

func TestConfidenceFloorEdge(t *testing.T) {
	conf := 0.75
	records := []Record{
		{ID: "a", Label: "spam", Confidence: &conf},
		{ID: "b", Label: "spam"},
	}
	got := Filter(records, nil, 0.75)
	if len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("got %+v, want only the scored row", got)
	}
	if kept := Filter(records, nil, 0); len(kept) != 2 {
		t.Fatalf("floor 0 should keep both rows, got %d", len(kept))
	}
}
