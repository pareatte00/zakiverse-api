package cardtag

import (
	"regexp"
	"strings"
)

var multiSpace = regexp.MustCompile(`\s{2,}`)

func normalizeName(name string) string {
	return strings.ToLower(multiSpace.ReplaceAllString(strings.TrimSpace(name), " "))
}
