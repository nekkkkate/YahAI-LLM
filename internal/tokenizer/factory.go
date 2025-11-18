package tokenizer

import (
	"regexp"
)

func NewTokenizer() Tokenizer {
	return &SimpleTokenizer{
		regexp.MustCompile(`[\p{L}\p{N}]+`),
	}
}

type SimpleTokenizer struct {
	re *regexp.Regexp
}

func (t *SimpleTokenizer) CountTokens(text string) int {

	if len(text) == 0 {
		return len(text)
	}

	tokens := t.re.FindAllString(text, -1)

	return len(tokens)
}
