package main

import (
	"strconv"
	"strings"
)

// the function convert hex and bin to decimal
func HexAndBin(sentence string) string {
	word := strings.Fields(sentence)
	for i := 0; i < len(word); i++ {
		switch word[i] {
		case "(hex)":
			num, err := strconv.ParseInt(word[i-1], 16, 64)
			if err != nil {
				return "error"
			}
			word[i-1] = strconv.FormatInt(num, 10)
			// Binary number
		case "(bin)":
			num, err := strconv.ParseInt(word[i-1], 2, 64)
			if err != nil {
				return "errro"
			}

			word[i-1] = strconv.FormatInt(num, 10)
			word = append(word[:i], word[i+1:]...)
			i--

		}
	}
	return strings.Join(word, " ")
}
