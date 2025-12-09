package input

import "strings"

func CleanInput(text string) []string {
	words := strings.Fields(text)
	return lowerInput(words)
}

func lowerInput(words []string) []string {
	for i:=0; i<len(words); i++ {
		words[i] = strings.ToLower(words[i])
	}
	return words
}
