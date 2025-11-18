package tokenizer

import (
	"testing"
)

var TestCases = []struct {
	Name     string
	Text     string
	Expected int
	Comment  string
}{
	{"Empty string", "", 0, "Пустая строка"},
	{"One word", "Hello", 1, "Одно слово = 1 токен"},
	{"Two words", "Hello world", 2, "Два слова = 2 токена"},
	{"Simple sentence", "The quick brown fox jumps over the lazy dog", 9, "Классическая фраза для тестирования"},
	{"With punctuation", "Hello, world! How are you?", 5, "Знаки препинания не считаются словами"},
	{"Numbers", "I have 42 apples and 3 oranges", 7, "Числа считаются как отдельные слова"},
	{"Special characters", "Email user@example.com Phone +15551234", 6, "Email и телефон как отдельные слова"},
	{"Russian text", "Привет мир! Как дела?", 4, "Русский текст"},
	{"Mixed languages", "Hello мир! How дела?", 4, "Смешанный английский и русский"},
	{"Long text", "This is a very long text that contains many words and should be properly tokenized according to the rules of the tokenizer implementation. It should handle various types of content including numbers, punctuation, and special characters.", 36, "Длинный текст для проверки производительности"},
	{"Code snippet", "func main fmt.Println Hello World", 6, "Код на Go (без символов)"},
	{"JSON", "name John age 30 city New York", 7, "JSON структура (без символов)"},
	{"URLs", "Visit https://example.com for more information", 7, "URL в тексте"},
	{"Whitespace", "   multiple    spaces   ", 2, "Множественные пробелы"},
	{"Newlines", "Line 1\nLine 2\nLine 3", 6, "Переносы строк"},
}

func TestTokenizerAccuracy(t *testing.T) {
	tokenizer := NewTokenizer()
	for _, tc := range TestCases {
		t.Run(tc.Name, func(t *testing.T) {
			count := tokenizer.CountTokens(tc.Text)
			if count != tc.Expected {
				t.Errorf("CountTokens(%q) = %d, want %d. %s", tc.Text, count, tc.Expected, tc.Comment)
			}
		})
	}
}
