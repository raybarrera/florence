package lexer

import (
	"fmt"
	"strconv"
)

type TokenType string

type Tok struct {
	Type    Token
	Lexeme  string
	Literal string
	Line    int
}

func (t Tok) String() string {
	return fmt.Sprintf("Type %v, Lexeme %q, Literal %q, Line %d", t.Type, t.Lexeme, t.Literal, t.Line)
}

type Token int

const (
	ILLEGAL Token = iota
	EOF           // End of File
	COMMENT

	IDENT  // main
	INT    // 1234
	FLOAT  // 1.25
	CHAR   // 'a'
	STRING // "abc"

	// Infix Operators
	ADD      // +
	SUB      // -
	MUL      // *
	DIV      // /
	MOD      // %
	AND      // &
	OR       // |
	XOR      // ^
	SHL      // <<
	SHR      // >>
	LAND     // &&
	LOR      // ||
	LARROW   // <-
	RARROW   // ->
	EQL      // ==
	LESS     // <
	GREATER  // >
	NEQ      // !=
	LEQ      // <=
	GEQ      // >=
	DEFINE   // :=
	ELLIPSIS // ...

	NOT        // !
	ASSIGN     // =
	INC        // ++
	DEC        // --
	ADD_ASSIGN // +=
	SUB_ASSIGN // -=
	MUL_ASSIGN // *=
	DIV_ASSIGN // /=
	MOD_ASSIGN // %=
	SCOPE      // ::
	AT         // @

	delimiterBegin
	LPAREN   // (
	LBRACKET // [
	LBRACE   // {
	COMMA    // ,
	PERIOD   // .

	RPAREN    // )
	RBRACKET  // ]
	RBRACE    // }
	SEMICOLON // ;
	COLON     // :
	delimiterEnd

	keywordBegin
	TRUE
	FALSE
	IF
	ELSE
	RETURN
	STRUCT
	TRAIT
	CASE
	SWITCH
	IMPORT
	FN
	PACKAGE
	PROGRAM
	IT
	WHILE
	VAR
	CHAN
	TYPE
	keywordEnd
)

var tokens = [...]string{
	ILLEGAL: "ILLEGAL",
	EOF:     "EOF",
	COMMENT: "COMMENT",

	IDENT:  "IDENT",
	INT:    "INT",
	FLOAT:  "FLOAT",
	CHAR:   "CHAR",
	STRING: "STRING",

	ADD:      "+",
	SUB:      "-",
	MUL:      "*",
	DIV:      "/",
	MOD:      "%",
	AND:      "&",
	OR:       "|",
	XOR:      "^",
	SHL:      "<<",
	SHR:      ">>",
	LAND:     "&&",
	LOR:      "||",
	LARROW:   "<-",
	RARROW:   "->",
	EQL:      "==",
	LESS:     "<",
	GREATER:  ">",
	NEQ:      "!=",
	LEQ:      "<=",
	GEQ:      ">=",
	DEFINE:   ":=",
	ELLIPSIS: "...",

	NOT:        "!",
	ASSIGN:     "=",
	INC:        "++",
	DEC:        "--",
	ADD_ASSIGN: "+=",
	SUB_ASSIGN: "-=",
	MUL_ASSIGN: "*=",
	DIV_ASSIGN: "/=",
	MOD_ASSIGN: "%=",
	SCOPE:      "::",
	AT:         "@",

	LPAREN:   "(",
	LBRACKET: "[",
	LBRACE:   "{",
	COMMA:    ",",
	PERIOD:   ".",

	RPAREN:    ")",
	RBRACKET:  "]",
	RBRACE:    "}",
	SEMICOLON: ";",
	COLON:     ":",

	TRUE:    "true",
	FALSE:   "false",
	IF:      "if",
	ELSE:    "else",
	RETURN:  "return",
	STRUCT:  "struct",
	TRAIT:   "trait",
	CASE:    "case",
	SWITCH:  "switch",
	IMPORT:  "import",
	FN:      "fn",
	PACKAGE: "package",
	PROGRAM: "program",
	IT:      "it",
	WHILE:   "while",
	VAR:     "var",
	CHAN:    "chan",
	TYPE:    "type",
}

func (tok Token) String() string {
	s := ""
	if tok >= 0 && tok < Token(len(tokens)) {
		s = tokens[tok]
	}
	if s == "" {
		s = "token(" + strconv.Itoa(int(tok)) + ")"
	}
	return s
}

var keywords map[string]Token

func init() {
	keywords = make(map[string]Token)
	for i := keywordBegin + 1; i < keywordEnd; i++ {
		keywords[tokens[i]] = Token(i)
	}
}

func Lookup(ident string) Token {
	if tok, isKeyword := keywords[ident]; isKeyword {
		return tok
	}
	return IDENT
}
