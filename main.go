package main

import (
	"container/heap"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/albert-saclot/cmd-log-processor/internal/filter"
	"github.com/albert-saclot/cmd-log-processor/internal/model"
	"github.com/albert-saclot/cmd-log-processor/internal/parser"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <log-folder> [filter=value...]")
		fmt.Println("Examples:")
		fmt.Println("	> go run main.go ./data service=auth")
		fmt.Println("	> go run main.go ./data service=auth level=warning")
		fmt.Println("	> go run main.go ./data from=2025-10-28T10:00:00Z to=2025-10-31T11:00:00Z")
		os.Exit(1)
	}

	// [1] capture command arguements
	directory := os.Args[1]
	// [2] retrieve and process filters
	filters, err := filter.ProcessFilters(os.Args[2:])
	if err != nil {
		log.Fatalf("%+v", err)
	}

	h := &model.LogEntryHeap{}
	heap.Init(h)

	var mu sync.Mutex // protect shared state from concurrent access
	matchCount := 0
	totalCount := 0

	// [3] load and parse all log entries in directory
	if err := parser.StreamLogFilesWithConcurrency(directory, func(entry parser.LogEntry) bool {
		mu.Lock()
		totalCount++
		mu.Unlock()

		if filter.ApplyFilter(entry, filters) {
			mu.Lock()
			matchCount++
			heap.Push(h, entry)
			mu.Unlock()
			return true
		}

		return false
	}); err != nil {
		log.Fatalf("failed loading all json log files in %s | %+v", directory, err)
	}

	fmt.Println("\n------------------------------- RESULTS ------------------------------------------------")
	// [4] print out results - side effect is that the order of the fields are alphabetical
	for h.Len() > 0 {
		entry := heap.Pop(h).(parser.LogEntry)
		j, _ := json.Marshal(&entry)
		fmt.Printf("%s\n", string(j))
	}
}
