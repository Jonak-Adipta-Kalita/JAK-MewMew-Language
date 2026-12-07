package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	// Identifiers + literals
	IDENTIFIER = "IDENTIFIER"
	INT        = "INT"
	FLOAT      = "FLOAT"
	STRING     = "STRING"

	// Operators
	ASSIGN   = "="
	PLUS     = "+"
	MINUS    = "-"
	ASTERISK = "*"
	SLASH    = "/"
	PERCENT  = "%"

	PLUS_ASSIGN     = "+="
	MINUS_ASSIGN    = "-="
	ASTERISK_ASSIGN = "*="
	SLASH_ASSIGN    = "/="

	EQ     = "=="
	NOT_EQ = "!="
	LT     = "<"
	GT     = ">"
	LT_EQ  = "<="
	GT_EQ  = ">="

	RANGE = ".."

	// Delimiters
	COMMA     = ","
	SEMICOLON = ";"
	COLON     = ":"
	DOT       = "."

	LPAREN   = "("
	RPAREN   = ")"
	LBRACE   = "{"
	RBRACE   = "}"
	LBRACKET = "["
	RBRACKET = "]"

	// KEYWORDS
	CAT       = "CAT"
	KIT       = "KIT"
	TRICK     = "TRICK"
	KNOCK     = "KNOCK"
	SNIFF     = "SNIFF"
	SNIFFMORE = "SNIFFMORE"
	HISS      = "HISS"
	ZOOMIES   = "ZOOMIES"
	CHASE     = "CHASE"
	IN        = "IN"
	NAP       = "NAP"
	SHRUG     = "SHRUG"
	LEAP      = "LEAP"
	LAND      = "LAND"
	PAWS      = "PAWS"
	TREAT     = "TREAT"
	NOPE      = "NOPE"
	ZZZ       = "ZZZ"
	AND       = "AND"
	OR        = "OR"
	NOT       = "NOT"
)

var keywords = map[string]TokenType{
	"cat":       CAT,
	"kit":       KIT,
	"trick":     TRICK,
	"knock":     KNOCK,
	"sniff":     SNIFF,
	"sniffmore": SNIFFMORE,
	"hiss":      HISS,
	"zoomies":   ZOOMIES,
	"chase":     CHASE,
	"in":        IN,
	"nap":       NAP,
	"shrug":     SHRUG,
	"leap":      LEAP,
	"land":      LAND,
	"paws":      PAWS,
	"treat":     TREAT,
	"nope":      NOPE,
	"zzz":       ZZZ,
	"and":       AND,
	"or":        OR,
	"not":       NOT,
}

func LookupIdent(identifier string) TokenType {
	if tok, ok := keywords[identifier]; ok {
		return tok
	}
	return IDENTIFIER
}
