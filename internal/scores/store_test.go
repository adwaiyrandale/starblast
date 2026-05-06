package scores

import (
	"os"
	"testing"
	"time"
)

func TestSaveAndLoad(t *testing.T) {
	f, err := os.CreateTemp("", "scores*.json")
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	path := f.Name()
	defer os.Remove(path)

	store := &Store{Path: path}
	entry := ScoreEntry{
		Name:       "ACE",
		Score:      1234,
		Wave:       3,
		Mode:       "solo",
		ShipDesign: 1,
		Timestamp:  time.Now(),
	}
	if err := store.Save(entry); err != nil {
		t.Fatalf("save: %v", err)
	}

	entries, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("want 1 entry, got %d", len(entries))
	}
	if entries[0].Name != "ACE" || entries[0].Score != 1234 {
		t.Fatalf("entry mismatch: %+v", entries[0])
	}
}

func TestTopN(t *testing.T) {
	entries := []ScoreEntry{
		{Score: 100}, {Score: 500}, {Score: 200},
	}
	top := TopN(entries, 2)
	if len(top) != 2 {
		t.Fatalf("want 2, got %d", len(top))
	}
	if top[0].Score != 500 {
		t.Fatalf("want 500 first, got %d", top[0].Score)
	}
}
