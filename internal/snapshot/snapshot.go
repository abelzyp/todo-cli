package snapshot

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

// Snapshot 记录一次 commit 时刻的 TODO 统计快照。
type Snapshot struct {
	Commit    string         `json:"commit"`
	Timestamp time.Time      `json:"timestamp"`
	Counts    map[string]int `json:"counts"`
	OldestAge int            `json:"oldest_age"`
	Total     int            `json:"total"`
}

// Append 将一条快照追加到 JSON Lines 文件（每行一个 JSON 对象）。
func Append(path string, s Snapshot) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	if err := json.NewEncoder(f).Encode(s); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Load 从 JSON Lines 文件读取所有快照，文件不存在返回空切片和 nil error。
func Load(path string) ([]Snapshot, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var snaps []Snapshot
	dec := json.NewDecoder(f)
	for dec.More() {
		var s Snapshot
		if err := dec.Decode(&s); err != nil {
			return nil, fmt.Errorf("snapshot: decode record #%d in %q: %w", len(snaps)+1, path, err)
		}
		snaps = append(snaps, s)
	}
	return snaps, nil
}
