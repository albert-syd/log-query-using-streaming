package filter_test

import (
	"encoding/json"
	"testing"

	"github.com/albert-saclot/cmd-log-processor/internal/filter"
	"github.com/albert-saclot/cmd-log-processor/internal/parser"
)

func TestApplyFilters(t *testing.T) {
	t.Parallel()

	sample1 := `{"timestamp":"2025-10-28T10:00:00Z","service":"auth","level":"error","message":"Invalid token"}`
	sample2 := `{"timestamp":"2025-10-28T10:00:01Z","service":"payments","level":"info","message":"Payment completed"}`
	sample3 := `{"timestamp":"2025-10-28T10:00:02Z","service":"auth","level":"warning","message":"Slow login"}`
	sample4 := `{"timestamp":"2025-10-28T10:00:03Z","service":"api","level":"info","message":"Request processed"}`

	var entry1, entry2, entry3, entry4 parser.LogEntry
	json.Unmarshal([]byte(sample1), &entry1)
	json.Unmarshal([]byte(sample2), &entry2)
	json.Unmarshal([]byte(sample3), &entry3)
	json.Unmarshal([]byte(sample4), &entry4)

	tests := [...]struct {
		name    string
		entries []parser.LogEntry
		filters map[string][]string
		want    int
	}{
		{
			name:    "should successfully apply filter",
			entries: []parser.LogEntry{entry1, entry2, entry3},
			filters: map[string][]string{"service": {"auth"}},
			want:    2,
		},
		{
			name:    "should successfully apply multiple filters",
			entries: []parser.LogEntry{entry1, entry2, entry3},
			filters: map[string][]string{"service": {"auth"}, "level": {"warning"}},
			want:    1,
		},
		{
			name:    "should return empty if filter does not exist",
			entries: []parser.LogEntry{entry1, entry2, entry3},
			filters: map[string][]string{"random": {"entry"}},
			want:    0,
		},
		{
			name:    "should still return all if no filter",
			entries: []parser.LogEntry{entry1, entry2, entry3},
			filters: map[string][]string{},
			want:    3,
		},
		{
			name:    "should apply OR logic within single filter (comma-separated)",
			entries: []parser.LogEntry{entry1, entry2, entry3, entry4},
			filters: map[string][]string{"service": {"auth", "api"}}, // OR: auth OR api
			want:    3,                                               // entry1 (auth), entry3 (auth), entry4 (api)
		},
		{
			name:    "should apply AND between filters with OR within filter",
			entries: []parser.LogEntry{entry1, entry2, entry3, entry4},
			filters: map[string][]string{"service": {"auth", "api"}, "level": {"info"}}, // (auth OR api) AND info
			want:    1,                                                                  // only entry4 (api + info)
		},
		{
			name:    "should handle OR with no matches",
			entries: []parser.LogEntry{entry1, entry2, entry3},
			filters: map[string][]string{"service": {"database", "cache"}},
			want:    0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var filtered []parser.LogEntry
			for _, entry := range tt.entries {
				if filter.ApplyFilter(entry, tt.filters) {
					filtered = append(filtered, entry)
				}
			}
			if len(filtered) != tt.want {
				t.Errorf("Expected result size is incorrect | got: %v, want %v", len(filtered), tt.want)
			}
		})
	}
}

func TestProcessFilters(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		name    string
		args    []string
		want    map[string][]string
		wantErr bool
	}{
		{
			name:    "should parse single filter",
			args:    []string{"service=auth"},
			want:    map[string][]string{"service": {"auth"}},
			wantErr: false,
		},
		{
			name:    "should parse multiple filters",
			args:    []string{"service=auth", "level=error"},
			want:    map[string][]string{"service": {"auth"}, "level": {"error"}},
			wantErr: false,
		},
		{
			name:    "should parse OR filter (comma-separated)",
			args:    []string{"service=auth,api"},
			want:    map[string][]string{"service": {"auth", "api"}},
			wantErr: false,
		},
		{
			name:    "should parse mixed filters with OR",
			args:    []string{"service=auth,api,payments", "level=error,warning"},
			want:    map[string][]string{"service": {"auth", "api", "payments"}, "level": {"error", "warning"}},
			wantErr: false,
		},
		{
			name:    "should fail on invalid filter format",
			args:    []string{"invalid"},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := filter.ProcessFilters(tt.args)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ProcessFilters() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("ProcessFilters() unexpected error: %v", err)
				return
			}

			if len(got) != len(tt.want) {
				t.Errorf("ProcessFilters() got %v filters, want %v", len(got), len(tt.want))
				return
			}

			for key, wantValues := range tt.want {
				gotValues, exists := got[key]
				if !exists {
					t.Errorf("ProcessFilters() missing key: %s", key)
					continue
				}

				if len(gotValues) != len(wantValues) {
					t.Errorf("ProcessFilters() for key %s got %v values, want %v", key, len(gotValues), len(wantValues))
					continue
				}

				for i, wantValue := range wantValues {
					if gotValues[i] != wantValue {
						t.Errorf("ProcessFilters() for key %s[%d] = %v, want %v", key, i, gotValues[i], wantValue)
					}
				}
			}
		})
	}
}

func TestTimeRangeFilter(t *testing.T) {
	t.Parallel()

	entry1 := parser.LogEntry{"timestamp": "2025-10-28T10:00:00Z", "service": "auth"}
	entry2 := parser.LogEntry{"timestamp": "2025-10-29T10:00:00Z", "service": "auth"}
	entry3 := parser.LogEntry{"timestamp": "2025-10-30T10:00:00Z", "service": "auth"}

	tests := [...]struct {
		name    string
		entries []parser.LogEntry
		filters map[string][]string
		want    int
	}{
		{
			name:    "should filter by 'from' timestamp",
			entries: []parser.LogEntry{entry1, entry2, entry3},
			filters: map[string][]string{"from": {"2025-10-29T00:00:00Z"}},
			want:    2, // entry2 and entry3
		},
		{
			name:    "should filter by 'to' timestamp",
			entries: []parser.LogEntry{entry1, entry2, entry3},
			filters: map[string][]string{"to": {"2025-10-29T23:59:59Z"}},
			want:    2, // entry1 and entry2
		},
		{
			name:    "should filter by timestamp range",
			entries: []parser.LogEntry{entry1, entry2, entry3},
			filters: map[string][]string{"from": {"2025-10-28T12:00:00Z"}, "to": {"2025-10-29T23:59:59Z"}},
			want:    1, // only entry2
		},
		{
			name:    "should handle timestamp with other filters",
			entries: []parser.LogEntry{entry1, entry2, entry3},
			filters: map[string][]string{"service": {"auth"}, "from": {"2025-10-29T00:00:00Z"}},
			want:    2, // entry2 and entry3
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var filtered []parser.LogEntry
			for _, entry := range tt.entries {
				if filter.ApplyFilter(entry, tt.filters) {
					filtered = append(filtered, entry)
				}
			}
			if len(filtered) != tt.want {
				t.Errorf("Expected result size is incorrect | got: %v, want %v", len(filtered), tt.want)
			}
		})
	}
}
