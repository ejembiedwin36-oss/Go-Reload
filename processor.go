package main

import "strings"

func ProcessFile(s string) string {
	//call all the functions in other files here

	word := strings.Split(s, "\n")

	for i := 0; i < len(word); i++ {
		word[i] = HexAndBin(word[i])
		word[i] = CaseHandling(word[i])
		word[i] = FixQuotes(word[i])
		word[i] = FixArticles(word[i])
		word[i] = HandlePunctuations(word[i])

	}

	return strings.Join(word, "\n")
}
