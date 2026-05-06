package scores

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type ScoreEntry struct {
	Name       string    `json:"name"`
	Score      int       `json:"score"`
	Wave       int       `json:"wave"`
	Mode       string    `json:"mode"`
	ShipDesign int       `json:"ship"`
	Timestamp  time.Time `json:"ts"`
}

type Store struct {
	Path string
}

func DefaultStore() *Store {
	dir, _ := os.UserHomeDir()
	path := filepath.Join(dir, ".local", "share", "starblast", "scores.json")
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	return &Store{Path: path}
}

func (s *Store) Load() ([]ScoreEntry, error) {
	data, err := os.ReadFile(s.Path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []ScoreEntry
	return entries, json.Unmarshal(data, &entries)
}

func (s *Store) Save(entry ScoreEntry) error {
	entries, err := s.Load()
	if err != nil {
		entries = nil
	}
	entries = append(entries, entry)
	if len(entries) > 100 {
		entries = TopN(entries, 100)
	}
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.Path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, s.Path)
}

func TopN(entries []ScoreEntry, n int) []ScoreEntry {
	sorted := make([]ScoreEntry, len(entries))
	copy(sorted, entries)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Score > sorted[j].Score
	})
	if n > len(sorted) {
		n = len(sorted)
	}
	return sorted[:n]
}
