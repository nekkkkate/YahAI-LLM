package tokenizer

type Tokenizer interface {
	CountTokens(text string) int
}
