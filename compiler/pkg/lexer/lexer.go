package lexer

import (
	"io"
	"unicode"
	"unicode/utf8"
)

type Lexer struct {
	src        []byte
	start      int
	current    int
	line       int
	insertSemi bool
	eofIssued  bool
}

func NewLexer(reader io.Reader) *Lexer {
	src, err := io.ReadAll(reader)
	if err != nil {
		src = []byte{}
	}
	return &Lexer{
		src:  src,
		line: 1,
	}
}

func (l *Lexer) isAtEnd() bool {
	return l.current >= len(l.src)
}

func (l *Lexer) advance() rune {
	r, size := utf8.DecodeRune(l.src[l.current:])
	l.current += size
	return r
}

func (l *Lexer) peek() rune {
	if l.isAtEnd() {
		return 0
	}
	r, _ := utf8.DecodeRune(l.src[l.current:])
	return r
}

func (l *Lexer) peekNext() rune {
	if l.current >= len(l.src) {
		return 0
	}
	_, size := utf8.DecodeRune(l.src[l.current:])
	nextOffset := l.current + size
	if nextOffset >= len(l.src) {
		return 0
	}
	r, _ := utf8.DecodeRune(l.src[nextOffset:])
	return r
}

func (l *Lexer) match(expected rune) bool {
	if l.isAtEnd() {
		return false
	}
	r, size := utf8.DecodeRune(l.src[l.current:])
	if r != expected {
		return false
	}
	l.current += size
	return true
}

func (l *Lexer) makeTok(t Token) Tok {
	lexeme := string(l.src[l.start:l.current])
	l.updateInsertSemi(t)
	return Tok{
		Type:    t,
		Lexeme:  lexeme,
		Literal: lexeme,
		Line:    l.line,
	}
}

func (l *Lexer) updateInsertSemi(t Token) {
	switch t {
	case IDENT, INT, FLOAT, CHAR, STRING,
		RETURN, TRUE, FALSE, IT,
		INC, DEC, RPAREN, RBRACKET, RBRACE, ELLIPSIS:
		l.insertSemi = true
	default:
		l.insertSemi = false
	}
}

func (l *Lexer) Scan() Tok {
	for {
		if l.isAtEnd() {
			if l.insertSemi {
				l.insertSemi = false
				return Tok{
					Type:    SEMICOLON,
					Lexeme:  "\n",
					Literal: ";",
					Line:    l.line,
				}
			}
			if l.eofIssued {
				return Tok{Type: EOF, Line: l.line}
			}
			l.eofIssued = true
			return Tok{Type: EOF, Line: l.line}
		}

		l.start = l.current
		r := l.advance()

		switch r {
		case ' ', '\t', '\r':
			// skip whitespace
		case '\n':
			l.line++
			if l.insertSemi {
				l.insertSemi = false
				return Tok{
					Type:    SEMICOLON,
					Lexeme:  "\n",
					Literal: ";",
					Line:    l.line - 1,
				}
			}
		case '/':
			if l.match('/') {
				// Line comment
				for l.peek() != '\n' && !l.isAtEnd() {
					l.advance()
				}
			} else if l.match('*') {
				// Block comment
				for !l.isAtEnd() {
					if l.peek() == '\n' {
						l.line++
					}
					if l.advance() == '*' && l.peek() == '/' {
						l.advance()
						break
					}
				}
			} else {
				if l.match('=') {
					return l.makeTok(DIV_ASSIGN)
				}
				return l.makeTok(DIV)
			}
		case '+':
			if l.match('+') {
				return l.makeTok(INC)
			} else if l.match('=') {
				return l.makeTok(ADD_ASSIGN)
			}
			return l.makeTok(ADD)
		case '-':
			if l.match('-') {
				return l.makeTok(DEC)
			} else if l.match('=') {
				return l.makeTok(SUB_ASSIGN)
			} else if l.match('>') {
				return l.makeTok(RARROW)
			}
			return l.makeTok(SUB)
		case '*':
			if l.match('=') {
				return l.makeTok(MUL_ASSIGN)
			}
			return l.makeTok(MUL)
		case '%':
			if l.match('=') {
				return l.makeTok(MOD_ASSIGN)
			}
			return l.makeTok(MOD)
		case '&':
			if l.match('&') {
				return l.makeTok(LAND)
			}
			return l.makeTok(AND)
		case '|':
			if l.match('|') {
				return l.makeTok(LOR)
			}
			return l.makeTok(OR)
		case '^':
			return l.makeTok(XOR)
		case '@':
			return l.makeTok(AT)
		case '<':
			if l.match('-') {
				return l.makeTok(LARROW)
			} else if l.match('<') {
				return l.makeTok(SHL)
			} else if l.match('=') {
				return l.makeTok(LEQ)
			}
			return l.makeTok(LESS)
		case '>':
			if l.match('>') {
				return l.makeTok(SHR)
			} else if l.match('=') {
				return l.makeTok(GEQ)
			}
			return l.makeTok(GREATER)
		case '=':
			if l.match('=') {
				return l.makeTok(EQL)
			}
			return l.makeTok(ASSIGN)
		case '!':
			if l.match('=') {
				return l.makeTok(NEQ)
			}
			return l.makeTok(NOT)
		case ':':
			if l.match(':') {
				return l.makeTok(SCOPE)
			} else if l.match('=') {
				return l.makeTok(DEFINE)
			}
			return l.makeTok(COLON)
		case '.':
			if l.peek() == '.' && l.peekNext() == '.' {
				l.advance()
				l.advance()
				return l.makeTok(ELLIPSIS)
			}
			return l.makeTok(PERIOD)
		case '(':
			return l.makeTok(LPAREN)
		case ')':
			return l.makeTok(RPAREN)
		case '[':
			return l.makeTok(LBRACKET)
		case ']':
			return l.makeTok(RBRACKET)
		case '{':
			return l.makeTok(LBRACE)
		case '}':
			return l.makeTok(RBRACE)
		case ',':
			return l.makeTok(COMMA)
		case ';':
			return l.makeTok(SEMICOLON)
		case '"':
			return l.scanString()
		case '`':
			return l.scanBacktick()
		default:
			if unicode.IsDigit(r) {
				return l.scanNumber()
			} else if unicode.IsLetter(r) || r == '_' {
				return l.scanIdentifier()
			}
			return l.makeTok(ILLEGAL)
		}
	}
}

func (l *Lexer) scanString() Tok {
	for l.peek() != '"' && !l.isAtEnd() {
		if l.peek() == '\n' {
			l.line++
		}
		l.advance()
	}
	if l.isAtEnd() {
		return l.makeTok(ILLEGAL)
	}
	l.advance() // consume the closing quote
	// Literal value has quotes stripped
	val := string(l.src[l.start+1 : l.current-1])
	l.updateInsertSemi(STRING)
	return Tok{
		Type:    STRING,
		Lexeme:  string(l.src[l.start:l.current]),
		Literal: val,
		Line:    l.line,
	}
}

func (l *Lexer) scanBacktick() Tok {
	for l.peek() != '`' && !l.isAtEnd() {
		if l.peek() == '\n' {
			l.line++
		}
		l.advance()
	}
	if l.isAtEnd() {
		return l.makeTok(ILLEGAL)
	}
	l.advance() // consume closing backtick
	val := string(l.src[l.start+1 : l.current-1])
	l.updateInsertSemi(STRING) // backticks can end statements as string literals
	return Tok{
		Type:    STRING, // treat backtick literal as STRING type for ease
		Lexeme:  string(l.src[l.start:l.current]),
		Literal: val,
		Line:    l.line,
	}
}

func (l *Lexer) scanNumber() Tok {
	isFloat := false
	for unicode.IsDigit(l.peek()) {
		l.advance()
	}
	if l.peek() == '.' && unicode.IsDigit(l.peekNext()) {
		isFloat = true
		l.advance() // consume '.'
		for unicode.IsDigit(l.peek()) {
			l.advance()
		}
	}
	t := INT
	if isFloat {
		t = FLOAT
	}
	return l.makeTok(t)
}

func (l *Lexer) scanIdentifier() Tok {
	for unicode.IsLetter(l.peek()) || unicode.IsDigit(l.peek()) || l.peek() == '_' {
		l.advance()
	}
	lexeme := string(l.src[l.start:l.current])
	t := Lookup(lexeme)
	return l.makeTok(t)
}
