package lexer

import (
	"strings"

	"github.com/Jonak-Adipta-Kalita/JAK-MewMew-Language/token"
)

type Lexer struct {
	input          string
	position       int
	toReadPosition int
	ch             byte
}

func New(input string) *Lexer {
	l := &Lexer{
		input: input,
	}
	l.readChar()

	return l
}

func newToken(tokenType token.TokenType, ch byte) token.Token {
	return token.Token{Type: tokenType, Literal: string(ch)}
}

func (l *Lexer) NextToken() token.Token {
	var tok token.Token

	l.skipWhitespaceAndComments()

	switch l.ch {
	case '=':
		if l.peekChar() == '=' {
			tok = l.twoCharToken(token.EQ)
		} else {
			tok = newToken(token.ASSIGN, l.ch)
		}
	case '+':
		if l.peekChar() == '=' {
			tok = l.twoCharToken(token.PLUS_ASSIGN)
		} else {
			tok = newToken(token.PLUS, l.ch)
		}
	case '-':
		if l.peekChar() == '=' {
			tok = l.twoCharToken(token.MINUS_ASSIGN)
		} else {
			tok = newToken(token.MINUS, l.ch)
		}
	case '*':
		if l.peekChar() == '=' {
			tok = l.twoCharToken(token.ASTERISK_ASSIGN)
		} else {
			tok = newToken(token.ASTERISK, l.ch)
		}
	case '/':
		if l.peekChar() == '=' {
			tok = l.twoCharToken(token.SLASH_ASSIGN)
		} else {
			tok = newToken(token.SLASH, l.ch)
		}
	case '%':
		tok = newToken(token.PERCENT, l.ch)
	case '!':
		if l.peekChar() == '=' {
			tok = l.twoCharToken(token.NOT_EQ)
		} else {
			// Mewmew uses `not`, a lone '!' is not valid
			tok = newToken(token.ILLEGAL, l.ch)
		}
	case '<':
		if l.peekChar() == '=' {
			tok = l.twoCharToken(token.LT_EQ)
		} else {
			tok = newToken(token.LT, l.ch)
		}
	case '>':
		if l.peekChar() == '=' {
			tok = l.twoCharToken(token.GT_EQ)
		} else {
			tok = newToken(token.GT, l.ch)
		}
	case '.':
		if l.peekChar() == '.' {
			tok = l.twoCharToken(token.RANGE)
		} else {
			tok = newToken(token.DOT, l.ch)
		}
	case ',':
		tok = newToken(token.COMMA, l.ch)
	case ';':
		tok = newToken(token.SEMICOLON, l.ch)
	case ':':
		tok = newToken(token.COLON, l.ch)
	case '(':
		tok = newToken(token.LPAREN, l.ch)
	case ')':
		tok = newToken(token.RPAREN, l.ch)
	case '{':
		tok = newToken(token.LBRACE, l.ch)
	case '}':
		tok = newToken(token.RBRACE, l.ch)
	case '[':
		tok = newToken(token.LBRACKET, l.ch)
	case ']':
		tok = newToken(token.RBRACKET, l.ch)
	case '"':
		str, ok := l.readString()
		if ok {
			tok = token.Token{Type: token.STRING, Literal: str}
		} else {
			tok = token.Token{Type: token.ILLEGAL, Literal: str}
		}
	case 0:
		tok = token.Token{Type: token.EOF, Literal: ""}
	default:
		if isLetter(l.ch) {
			literal := l.readIdentifier()
			return token.Token{Type: token.LookupIdent(literal), Literal: literal}
		} else if isDigit(l.ch) {
			return l.readNumber()
		}
		tok = newToken(token.ILLEGAL, l.ch)
	}

	l.readChar()
	return tok
}

func (l *Lexer) readChar() {
	if l.toReadPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.toReadPosition]
	}

	l.position = l.toReadPosition
	l.toReadPosition += 1
}

func (l *Lexer) peekChar() byte {
	if l.toReadPosition >= len(l.input) {
		return 0
	}

	return l.input[l.toReadPosition]
}

func (l *Lexer) skipWhitespaceAndComments() {
	for {
		if l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
			l.readChar()
		} else if l.ch == '~' {
			for l.ch != '\n' && l.ch != 0 {
				l.readChar()
			}
		} else {
			return
		}
	}
}

func (l *Lexer) twoCharToken(t token.TokenType) token.Token {
	first := l.ch
	l.readChar()

	return token.Token{Type: t, Literal: string(first) + string(l.ch)}
}

func (l *Lexer) readIdentifier() string {
	start := l.position
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}

	return l.input[start:l.position]
}

func (l *Lexer) readNumber() token.Token {
	start := l.position
	for isDigit(l.ch) {
		l.readChar()
	}

	if l.ch == '.' && isDigit(l.peekChar()) {
		l.readChar()
		for isDigit(l.ch) {
			l.readChar()
		}

		return token.Token{Type: token.FLOAT, Literal: l.input[start:l.position]}
	}

	return token.Token{Type: token.INT, Literal: l.input[start:l.position]}
}

func (l *Lexer) readString() (string, bool) {
	var sb strings.Builder
	l.readChar()

	for l.ch != '"' {
		if l.ch == 0 {
			return sb.String(), false
		}

		if l.ch == '\\' {
			l.readChar()
			switch l.ch {
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			case 'r':
				sb.WriteByte('\r')
			case '"':
				sb.WriteByte('"')
			case '\\':
				sb.WriteByte('\\')
			case 0:
				return sb.String(), false
			default:
				sb.WriteByte('\\')
				sb.WriteByte(l.ch)
			}
		} else {
			sb.WriteByte(l.ch)
		}

		l.readChar()
	}

	return sb.String(), true
}

func isLetter(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}
