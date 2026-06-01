package main

import (
	"strings"
)

// It fix articles
func FixArticles(s string) string {
	word := strings.Fields(s)
	// loop through the length
	for i := 0; i < len(word)-1; i++ {
		new := strings.TrimLeft(strings.Join(word[i+1:], ""), "\"',.;:?!")
		if len(new) == 0 {
			continue
		}
		// check if vowel
		vow := strings.ContainsAny("aeiouhAEIOUH", string(new[0]))
		if word[i] == "a" && vow {
			word[i] = "an"
		} else if word[i] == "A" && vow {
			word[i] = "An"
		} else if word[i] == "an" && !vow {
			word[i] = "a"
		} else if word[i] == "An" && !vow {
			word[i] = "A"
		}

	}
	return strings.Join(word, " ")
}
