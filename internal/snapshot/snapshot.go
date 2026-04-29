package snapshot

import (
	"time"

	"github.com/local/todo-cli/internal/parser"
)

// Snapshot 代表某个 commit 时间点的 TODO 快照。
type Snapshot struct {
	Commit    string           `json:"commit"`
	Timestamp time.Time        `json:"timestamp"`
	Total     int              `json:"total"`
	Items     []parser.TodoItem `json:"items,omitempty"`
}
