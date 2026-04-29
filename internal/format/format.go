package format

import (
	"github.com/local/todo-cli/internal/parser"
	"github.com/local/todo-cli/internal/snapshot"
)

// ItemFormatter 渲染 TodoItem 列表。
type ItemFormatter interface {
	Render(items []parser.TodoItem)
}

// SnapshotFormatter 渲染快照趋势。
type SnapshotFormatter interface {
	RenderSnapshots(snaps []snapshot.Snapshot)
}
