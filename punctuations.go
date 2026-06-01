package main

import (
	"regexp"
	"strings"
)

// this function handles punctuations
func HandlePunctuations(sentence string) string {
	reg := regexp.MustCompile(`\s*([,.;/?:!])`)
	sentence = reg.ReplaceAllString(sentence, "$1")

	red := regexp.MustCompile(`([,./;?:!])(\s*)(\w)`)
	sentence = red.ReplaceAllString(sentence, "$1 $3")

	return strings.Join(strings.Fields(sentence), " ")

}
