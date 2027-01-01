package main

import "strings"

var CRLF = "\r\n"

func slice_contains(s []string, substr string) bool {
	for _, str := range s {
		if strings.Contains(str, substr) {
			return true
		}
	}
	return false
}
