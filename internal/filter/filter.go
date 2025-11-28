package filter

import (
	"fmt"
	"strings"

	"github.com/albert-saclot/cmd-log-processor/internal/parser"
)

// ProcessFilters take the list of filters to apply
func ProcessFilters(args []string) (map[string][]string, error) {

	filters := make(map[string][]string)
	for _, filter := range args {
		pair := strings.SplitN(filter, "=", 2)
		if len(pair) != 2 {
			return nil, fmt.Errorf("invalid filter %s", filter)
		}
		filters[pair[0]] = strings.Split(pair[1], ",")
	}

	return filters, nil
}

func ApplyFilter(entry parser.LogEntry, filters map[string][]string) bool {

	// [1] separate other filters from `time range` then check if matches
	otherFilters := make(map[string][]string)
	for k, v := range filters {
		if k != "from" && k != "to" {
			otherFilters[k] = v
		}
	}
	if !hasMatchFilters(entry, otherFilters) {
		return false
	}

	// [2] check timestamp if exists
	from := filters["from"]
	to := filters["to"]
	if !isWithinTimeRange(entry, from, to) {
		return false
	}

	return true
}

func hasMatchFilters(entry parser.LogEntry, filters map[string][]string) bool {

	for key, allowedValues := range filters {
		val, exists := entry[key]
		if !exists {
			return false
		}
		actualValue := fmt.Sprintf("%v", val)

		// check if actualValue matches ANY of the allowed values (OR logic)
		matched := false
		for _, allowedValue := range allowedValues {
			if strings.EqualFold(actualValue, allowedValue) {
				matched = true
				break
			}
		}

		if !matched {
			return false // this filter key didn't match any value
		}
	}

	return true
}

// filters log entries by timestamp range
func isWithinTimeRange(entry parser.LogEntry, from, to []string) bool {

	timestamp, exists := entry["timestamp"].(string)
	if !exists {
		return false
	}
	if len(from) == 1 && timestamp < from[0] {
		return false
	}
	if len(to) == 1 && timestamp > to[0] {
		return false
	}

	return true
}
