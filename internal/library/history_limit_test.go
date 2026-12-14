package library

import "testing"

func TestFirstReturnsLimitedSnapshot(t *testing.T) {
	var history History
	history.Played(Recent{Path: "first"})
	history.Played(Recent{Path: "last"})
	items := history.First(1)
	if len(items) != 1 || items[0].Path != "last" {
		t.Fatalf("recent entries: %v", items)
	}
	items[0].Path = "changed"
	if history.First(2)[0].Path != "last" || len(history.First(-1)) != 0 {
		t.Fatal("invalid history snapshot")
	}
}
