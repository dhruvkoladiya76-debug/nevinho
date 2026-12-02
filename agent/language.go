package agent

import (
	"strings"
	"unicode"
)

// hasDevanagariProse checks ordinary text while ignoring code examples.
func hasDevanagariProse(s string) bool {
	inFence := false

	for _, line := range strings.Split(s, "\n") {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}

		parts := strings.Split(line, "`")
		for i, part := range parts {
			if i%2 == 1 {
				continue
			}
			for _, r := range part {
				if unicode.In(r, unicode.Devanagari) {
					return true
				}
			}
		}
	}
	return false
}
