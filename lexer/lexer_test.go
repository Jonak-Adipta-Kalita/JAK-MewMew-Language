package lexer

import (
	"os"
	"testing"

	"github.com/Jonak-Adipta-Kalita/JAK-MewMew-Language/token"
)

func TestNextToken(t *testing.T) {
	data, err := os.ReadFile("lexer_test.mew")
	if err != nil {
		t.Fatalf("could not read lexer_test.mew: %v", err)
	}
	input := string(data)

	tests := []struct {
		expectedType    token.TokenType
		expectedLiteral string
	}{
		// kit five = 5;
		{token.KIT, "kit"},
		{token.IDENTIFIER, "five"},
		{token.ASSIGN, "="},
		{token.INT, "5"},
		{token.SEMICOLON, ";"},
		// kit ten = 10;
		{token.KIT, "kit"},
		{token.IDENTIFIER, "ten"},
		{token.ASSIGN, "="},
		{token.INT, "10"},
		{token.SEMICOLON, ";"},
		// trick add(x, y) { x + y; };
		{token.TRICK, "trick"},
		{token.IDENTIFIER, "add"},
		{token.LPAREN, "("},
		{token.IDENTIFIER, "x"},
		{token.COMMA, ","},
		{token.IDENTIFIER, "y"},
		{token.RPAREN, ")"},
		{token.LBRACE, "{"},
		{token.IDENTIFIER, "x"},
		{token.PLUS, "+"},
		{token.IDENTIFIER, "y"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.SEMICOLON, ";"},
		// kit result = add(five, ten);
		{token.KIT, "kit"},
		{token.IDENTIFIER, "result"},
		{token.ASSIGN, "="},
		{token.IDENTIFIER, "add"},
		{token.LPAREN, "("},
		{token.IDENTIFIER, "five"},
		{token.COMMA, ","},
		{token.IDENTIFIER, "ten"},
		{token.RPAREN, ")"},
		{token.SEMICOLON, ";"},
		// cat PI = 3.14;
		{token.CAT, "cat"},
		{token.IDENTIFIER, "PI"},
		{token.ASSIGN, "="},
		{token.FLOAT, "3.14"},
		{token.SEMICOLON, ";"},
		// kit name = "hello meow";
		{token.KIT, "kit"},
		{token.IDENTIFIER, "name"},
		{token.ASSIGN, "="},
		{token.STRING, "hello meow"},
		{token.SEMICOLON, ";"},
		// kit kitten = 1;
		{token.KIT, "kit"},
		{token.IDENTIFIER, "kitten"},
		{token.ASSIGN, "="},
		{token.INT, "1"},
		{token.SEMICOLON, ";"},
		// sniff five < ten { knock treat; }
		{token.SNIFF, "sniff"},
		{token.IDENTIFIER, "five"},
		{token.LT, "<"},
		{token.IDENTIFIER, "ten"},
		{token.LBRACE, "{"},
		{token.KNOCK, "knock"},
		{token.TREAT, "treat"},
		{token.SEMICOLON, ";"},
		// } sniffmore five >= ten { knock nope; }
		{token.RBRACE, "}"},
		{token.SNIFFMORE, "sniffmore"},
		{token.IDENTIFIER, "five"},
		{token.GT_EQ, ">="},
		{token.IDENTIFIER, "ten"},
		{token.LBRACE, "{"},
		{token.KNOCK, "knock"},
		{token.NOPE, "nope"},
		{token.SEMICOLON, ";"},
		// } hiss { knock zzz; }
		{token.RBRACE, "}"},
		{token.HISS, "hiss"},
		{token.LBRACE, "{"},
		{token.KNOCK, "knock"},
		{token.ZZZ, "zzz"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		// zoomies five != 10 {
		{token.ZOOMIES, "zoomies"},
		{token.IDENTIFIER, "five"},
		{token.NOT_EQ, "!="},
		{token.INT, "10"},
		{token.LBRACE, "{"},
		// five += 1;
		{token.IDENTIFIER, "five"},
		{token.PLUS_ASSIGN, "+="},
		{token.INT, "1"},
		{token.SEMICOLON, ";"},
		// sniff five == 8 { nap }
		{token.SNIFF, "sniff"},
		{token.IDENTIFIER, "five"},
		{token.EQ, "=="},
		{token.INT, "8"},
		{token.LBRACE, "{"},
		{token.NAP, "nap"},
		{token.RBRACE, "}"},
		// shrug; }
		{token.SHRUG, "shrug"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		// chase i in 1..10 { i % 2; }
		{token.CHASE, "chase"},
		{token.IDENTIFIER, "i"},
		{token.IN, "in"},
		{token.INT, "1"},
		{token.RANGE, ".."},
		{token.INT, "10"},
		{token.LBRACE, "{"},
		{token.IDENTIFIER, "i"},
		{token.PERCENT, "%"},
		{token.INT, "2"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		// leap { 10 / 2 * 3 - 1; }
		{token.LEAP, "leap"},
		{token.LBRACE, "{"},
		{token.INT, "10"},
		{token.SLASH, "/"},
		{token.INT, "2"},
		{token.ASTERISK, "*"},
		{token.INT, "3"},
		{token.MINUS, "-"},
		{token.INT, "1"},
		{token.SEMICOLON, ";"},
		// } land e { e; }
		{token.RBRACE, "}"},
		{token.LAND, "land"},
		{token.IDENTIFIER, "e"},
		{token.LBRACE, "{"},
		{token.IDENTIFIER, "e"},
		{token.SEMICOLON, ";"},
		// } paws { not treat and nope or treat; }
		{token.RBRACE, "}"},
		{token.PAWS, "paws"},
		{token.LBRACE, "{"},
		{token.NOT, "not"},
		{token.TREAT, "treat"},
		{token.AND, "and"},
		{token.NOPE, "nope"},
		{token.OR, "or"},
		{token.TREAT, "treat"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.EOF, ""},
	}

	l := New(input)

	for i, tt := range tests {
		tok := l.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				i, tt.expectedType, tok.Type)
		}

		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
				i, tt.expectedLiteral, tok.Literal)
		}
	}
}
