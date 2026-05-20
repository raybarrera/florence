package lexer

import (
	"strings"
	"testing"
)

func TestLexerBasic(t *testing.T) {
	input := `:: program main
import { "foo" }
type game struct {
	int fps ` + "`" + `some data` + "`" + `
}
g := game{}
g.start()...
5 -> ch
<- ch
while true {
	return
}
`
	l := NewLexer(strings.NewReader(input))
	expected := []struct {
		expectedType Token
		expectedLex  string
	}{
		{SCOPE, "::"},
		{PROGRAM, "program"},
		{IDENT, "main"},
		{SEMICOLON, "\n"},

		{IMPORT, "import"},
		{LBRACE, "{"},
		{STRING, `"foo"`},
		{RBRACE, "}"},
		{SEMICOLON, "\n"},

		{TYPE, "type"},
		{IDENT, "game"},
		{STRUCT, "struct"},
		{LBRACE, "{"},
		{IDENT, "int"},
		{IDENT, "fps"},
		{STRING, "`some data`"},
		{SEMICOLON, "\n"},
		{RBRACE, "}"},
		{SEMICOLON, "\n"},

		{IDENT, "g"},
		{DEFINE, ":="},
		{IDENT, "game"},
		{LBRACE, "{"},
		{RBRACE, "}"},
		{SEMICOLON, "\n"},

		{IDENT, "g"},
		{PERIOD, "."},
		{IDENT, "start"},
		{LPAREN, "("},
		{RPAREN, ")"},
		{ELLIPSIS, "..."},
		{SEMICOLON, "\n"},

		{INT, "5"},
		{RARROW, "->"},
		{IDENT, "ch"},
		{SEMICOLON, "\n"},

		{LARROW, "<-"},
		{IDENT, "ch"},
		{SEMICOLON, "\n"},

		{WHILE, "while"},
		{TRUE, "true"},
		{LBRACE, "{"},
		{RETURN, "return"},
		{SEMICOLON, "\n"},
		{RBRACE, "}"},
		{SEMICOLON, "\n"},
		{EOF, ""},
	}

	for i, tt := range expected {
		tok := l.Scan()
		if tok.Type != tt.expectedType {
			t.Fatalf("[%d] type mismatch: expected %v (%q), got %v (%q)", i, tt.expectedType, tokens[tt.expectedType], tok.Type, tok.Lexeme)
		}
		if tt.expectedLex != "" && tok.Lexeme != tt.expectedLex {
			t.Fatalf("[%d] lexeme mismatch: expected %q, got %q", i, tt.expectedLex, tok.Lexeme)
		}
	}
}
