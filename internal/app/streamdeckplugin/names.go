package streamdeckplugin

import "fmt"

// uniqueName returns name when no item in taken carries it yet, and otherwise
// the name with the first free number behind it: "New", "New 2", "New 3".
// Everything the user adds by name goes through it, so two items in one list
// never look the same.
func uniqueName(name string, taken []string) string {
	inUse := make(map[string]bool, len(taken))
	for _, t := range taken {
		inUse[t] = true
	}
	if !inUse[name] {
		return name
	}
	for n := 2; ; n++ {
		if candidate := fmt.Sprintf("%s %d", name, n); !inUse[candidate] {
			return candidate
		}
	}
}

// thresholdNames lists the names of thresholds, for uniqueName.
func thresholdNames(thresholds []Threshold) []string {
	names := make([]string, len(thresholds))
	for i, t := range thresholds {
		names[i] = t.Name
	}
	return names
}
