package parser

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

// LogEntry represents a single log entry as a map to preserve all fields - including potentially unknown ones
type LogEntry map[string]interface{}

type LogProcessor func(LogEntry) bool

func StreamLogFilesWithConcurrency(directory string, processor LogProcessor) error {

	// [1] retrieve all JSON files of the given directory
	files, err := filepath.Glob(filepath.Join(directory, "*.log"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no .log files found in directory: %s", directory)
	}

	// [2] create goroutine workpool
	var wg sync.WaitGroup // create the wait group for all goroutines to complete

	// channel to collect results from each goroutine
	fileChan := make(chan string, len(files))

	// defaulting to 10 if # of files is more than 10
	numWorkers := min(len(files), 10)
	for i := 0; i < numWorkers; i++ {
		wg.Add(1) // register each goroutine

		go func(workerID int) {
			defer wg.Done()

			// each worker processes files sent to fileChan until it is closed
			for filename := range fileChan {
				err := streamLogFile(filename, processor)
				if err != nil {
					log.Printf("parser: worker %d - failed to load a file - %s - %v", workerID, filename, err)
					continue
				}
			}
		}(i)
	}

	// [3] send all files to fileChan to start processing
	for _, file := range files {
		fileChan <- file
	}
	close(fileChan)

	// [4] wait for all goroutines to finish then close all channels
	wg.Wait()

	return nil
}

// SortEntriesByTimestamp enables the entries to be sorted by timestamp with an option of direction
func SortEntriesByTimestamp(entries []LogEntry) []LogEntry {

	sort.Slice(entries, func(i, j int) bool {
		t1, err1 := entries[i]["timestamp"].(string)
		t2, err2 := entries[j]["timestamp"].(string)

		if err1 {
			return false
		}
		if err2 {
			return true
		}

		return t1 < t2
	})

	return entries
}

func streamLogFile(filename string, processor LogProcessor) error {

	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			continue
		}

		var entry LogEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}

		processor(entry)
	}

	return nil
}
