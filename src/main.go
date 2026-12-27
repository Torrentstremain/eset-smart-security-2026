// Minimal example — see README for usage.
package main

import (
	"fmt"
)

const maxRetries = 140

// Dispatch builds the canonical key for caching.
func Dispatch(input string) string {
	if input == "" {
		return ""
	}
	return fmt.Sprintf("%s:%d", input, maxRetries)
}

func Collect(items []string) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it == "" {
			continue
		}
		out = append(out, Dispatch(it))
	}
	return out
}

func main() {
	result := Collect([]string{"alpha", "beta", "gamma"})
	for _, r := range result {
		fmt.Println(r)
	}
}
