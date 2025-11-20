package tokenizer

import (
	"errors"
	"strings"
	"unicode"
)

type Lexer struct {
	input   string
	currPos int
	readPos int
	chr     byte
}

func NewLexer(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.readPos >= len(l.input) {
		l.chr = 0
	} else {
		l.chr = l.input[l.readPos]
	}
	l.currPos = l.readPos
	l.readPos++
}

func (l *Lexer) peekChar() byte {
	if l.readPos >= len(l.input) {
		return 0
	}
	return l.input[l.readPos]
}

func (l *Lexer) NextToken() Token {
	var tok Token

	l.skipWhiteSpace()

	switch l.chr {
	case '=':
		tok = newToken(ASSIGN, l.chr)
	case '+':
		tok = newToken(PLUS, l.chr)
	case '-':
		if l.peekChar() == '>' {
			l.readChar()
			tok = Token{Type: ARROW, Lit: "->"}
		} else {
			tok = newToken(ILLEGAL, l.chr)
		}
	case '>':
		if l.peekChar() == '>' {
			l.readChar()
			tok = Token{Type: COMPOSE, Lit: ">>"}
		} else {
			tok = newToken(ILLEGAL, l.chr)
		}
	case ',':
		tok = newToken(COMMA, l.chr)
	case ':':
		tok = newToken(COLON, l.chr)
	case '{':
		tok = newToken(LCURLY, l.chr)
	case '}':
		tok = newToken(RCURLY, l.chr)
	case '(':
		tok = newToken(LPAREN, l.chr)
	case ')':
		tok = newToken(RPAREN, l.chr)
	case '[':
		tok = newToken(LBRACE, l.chr)
	case ']':
		tok = newToken(RBRACE, l.chr)
	case '"':
		tok = newToken(STRING, l.chr)
	case 0:
		tok.Lit = ""
		tok.Type = EOF
	default:
		if isLetter(l.chr) {
			lit := l.readIdentifier()
			tok.Type = lookupIdentifier(lit)
			tok.Lit = lit
			return tok
		}

		if isDigit(l.chr) {
			lit, err := l.readNumber()
			if err != nil {
				return Token{Type: ILLEGAL, Lit: err.Error()}
			}

			if strings.Contains(lit, ".") {
				tok.Type = FLOAT
			} else {
				tok.Type = INT
			}
			return tok
		}

		tok = newToken(ILLEGAL, l.chr)
	}

	l.readChar()
	return tok
}

func (l *Lexer) skipWhiteSpace() {
	for l.chr == ' ' || l.chr == '\n' || l.chr == '\t' || l.chr == '\r' {
		l.readChar()
	}
}

// add underscore for unused
func isLetter(c byte) bool {
	return unicode.IsLetter(rune(c)) || c == '_'
}

func isDigit(c byte) bool {
	return '0' < c && c < '9'
}

func (l *Lexer) readIdentifier() string {
	startPos := l.currPos
	for isLetter(l.chr) || isDigit(l.chr) {
		l.readChar()
	}
	return l.input[startPos:l.currPos]
}

// check if valid float later
func (l *Lexer) readNumber() (string, error) {
	startPos := l.currPos
	hasDecimal := false

	for isDigit(l.chr) || l.chr == '.' {
		if l.chr == '.' {
			if hasDecimal || !isDigit(l.peekChar()) {
				l.readChar()
				return "", errors.New(l.input[startPos:l.currPos])
			}
			hasDecimal = true
		}
		l.readChar()
	}

	return l.input[startPos:l.currPos], nil
}
