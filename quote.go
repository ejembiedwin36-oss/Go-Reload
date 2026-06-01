package main

import (
	"regexp"
	"strings"
)

// this function handles quotations
func FixQuotes(sentence string) string {

	reg := regexp.MustCompile(`'\s*(.*?)\s*'`)
	sentence = reg.ReplaceAllString(sentence, "'$1'")

	// this lint is for double quote
	red := regexp.MustCompile(`"\s*(.*?)\s*"`)
	sentence = red.ReplaceAllString(sentence, `"$1"`)

	return strings.Join(strings.Fields(sentence), " ")

}
