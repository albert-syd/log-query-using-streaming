package parser_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/albert-saclot/cmd-log-processor/internal/parser"
	"github.com/google/go-cmp/cmp"
)

const content = `
{"timestamp":"2025-10-28T10:00:00Z","service":"auth","level":"error","message":"test"}
{"timestamp":"2025-10-28T10:00:01Z","service":"payments","level":"info","message":"test2"}
invalid json line
{"timestamp":"2025-10-28T10:00:02Z","service":"auth","level":"warning","message":"test3"}`

func TestStreamLogFiles(t *testing.T) {
	t.Parallel()

	// create temp directory meant for success
	tmpDirSuccess := t.TempDir()
	testFileSuccess := filepath.Join(tmpDirSuccess, "test.log")
	if err := os.WriteFile(testFileSuccess, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// create temp directory meant for empty directory
	tmpDirEmpty := t.TempDir()
	testFileEmpty := filepath.Join(tmpDirEmpty, "text.txt")
	if err := os.WriteFile(testFileEmpty, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	tests := [...]struct {
		name      string
		directory string
		want      []parser.LogEntry
		wantErr   bool
	}{
		{
			name:      "should be successful in loading",
			directory: tmpDirSuccess,
			want: []parser.LogEntry{
				{"timestamp": "2025-10-28T10:00:00Z", "service": "auth", "level": "error", "message": "test"},
				{"timestamp": "2025-10-28T10:00:01Z", "service": "payments", "level": "info", "message": "test2"},
				{"timestamp": "2025-10-28T10:00:02Z", "service": "auth", "level": "warning", "message": "test3"},
			},
			wantErr: false,
		},
		{
			name:      "should fail in loading",
			directory: tmpDirEmpty,
			want:      nil,
			wantErr:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []parser.LogEntry
			var mu sync.Mutex // protect the got slice from concurrent access

			processor := func(entry parser.LogEntry) bool {
				mu.Lock()
				got = append(got, entry)
				mu.Unlock()
				return true
			}

			gotErr := parser.StreamLogFilesWithConcurrency(tt.directory, processor)

			if tt.wantErr {
				if gotErr == nil {
					t.Errorf("StreamLogFiles() expected error but got none")
				}
				return
			}

			if gotErr != nil {
				t.Errorf("StreamLogFiles() unexpected error: %v", gotErr)
				return
			}

			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("StreamLogFiles() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestConcurrentFileProcessing(t *testing.T) {
	t.Parallel()

	// Create temp directory with multiple log files
	tmpDir := t.TempDir()

	// Create 5 log files to ensure concurrency is utilized
	for i := 0; i < 5; i++ {
		filename := filepath.Join(tmpDir, "test"+string(rune('A'+i))+".log")
		content := `{"timestamp":"2025-10-28T10:00:00Z","service":"auth","level":"info","message":"test"}
{"timestamp":"2025-10-28T10:00:01Z","service":"payments","level":"warning","message":"test2"}`
		if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
			t.Fatalf("failed to create test file: %v", err)
		}
	}

	var processedCount int
	var mu sync.Mutex

	processor := func(entry parser.LogEntry) bool {
		mu.Lock()
		processedCount++
		mu.Unlock()
		return true
	}

	err := parser.StreamLogFilesWithConcurrency(tmpDir, processor)
	if err != nil {
		t.Errorf("StreamLogFilesWithConcurrency() unexpected error: %v", err)
	}

	expectedCount := 5 * 2 // 5 files, 2 entries each
	if processedCount != expectedCount {
		t.Errorf("StreamLogFilesWithConcurrency() processed %d entries, want %d", processedCount, expectedCount)
	}
}

func TestMalformedJSONHandling(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.log")

	// Content with valid and invalid JSON lines
	content := `{"timestamp":"2025-10-28T10:00:00Z","service":"auth","level":"error","message":"valid1"}
invalid json line
{"incomplete":
{"timestamp":"2025-10-28T10:00:01Z","service":"payments","level":"info","message":"valid2"}
another invalid line
{"timestamp":"2025-10-28T10:00:02Z","service":"auth","level":"warning","message":"valid3"}`

	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	var got []parser.LogEntry
	var mu sync.Mutex

	processor := func(entry parser.LogEntry) bool {
		mu.Lock()
		got = append(got, entry)
		mu.Unlock()
		return true
	}

	err := parser.StreamLogFilesWithConcurrency(tmpDir, processor)
	if err != nil {
		t.Errorf("StreamLogFilesWithConcurrency() unexpected error: %v", err)
	}

	// Should only get 3 valid entries, invalid ones should be skipped
	if len(got) != 3 {
		t.Errorf("StreamLogFilesWithConcurrency() got %d entries, want 3 (invalid entries should be skipped)", len(got))
	}

	// Verify the valid entries were processed correctly
	validMessages := map[string]bool{"valid1": false, "valid2": false, "valid3": false}
	for _, entry := range got {
		msg, ok := entry["message"].(string)
		if ok {
			validMessages[msg] = true
		}
	}

	for msg, found := range validMessages {
		if !found {
			t.Errorf("StreamLogFilesWithConcurrency() missing expected message: %s", msg)
		}
	}
}
