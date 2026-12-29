package main

import "strings"

func slice_contains(s []string, substr string) bool {
	for _, str := range s {
		if strings.Contains(str, substr) {
			return true
		}
	}
	return false
}
