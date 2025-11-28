package model

import (
	"fmt"
	"time"

	"github.com/albert-saclot/cmd-log-processor/internal/parser"
)

type LogEntryHeap []parser.LogEntry

func (h LogEntryHeap) Len() int { return len(h) }

func (h LogEntryHeap) Less(i, j int) bool {
	// min-heap: earliest timestamp at top
	t1, err1 := extractTimestamp(h[i])
	t2, err2 := extractTimestamp(h[j])

	if err1 != nil {
		return false
	}
	if err2 != nil {
		return true
	}

	return t1.Before(t2)
}

func (h LogEntryHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *LogEntryHeap) Push(x interface{}) {
	*h = append(*h, x.(parser.LogEntry))
}

func (h *LogEntryHeap) Pop() interface{} {
	old := *h
	n := len(old)
	entry := old[n-1]
	*h = old[:n-1]
	return entry
}

// extractTimestamp parses timestamp from log entry
func extractTimestamp(entry parser.LogEntry) (time.Time, error) {
	timestampStr, ok := entry["timestamp"].(string)
	if !ok {
		return time.Time{}, fmt.Errorf("missing timestamp")
	}
	return time.Parse(time.RFC3339, timestampStr)
}
