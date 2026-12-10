package slug

import (
	"regexp"
	"strings"
)

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// Reserved values can't be used as a shop slug because they collide with routes.
var reserved = map[string]bool{"me": true}

func Make(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonAlnum.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")

	if len(s) > 100 {
		s = strings.Trim(s[:100], "-")
	}

	return s
}

func IsReserved(s string) bool {
	return reserved[s]
}
