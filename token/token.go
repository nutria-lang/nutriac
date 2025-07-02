package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

const (
	Illegal TokenType = "ILLEGAL"
	EOF     TokenType = "EOF"

	// Identifiers + literals
	Ident  TokenType = "IDENT"
	Int    TokenType = "INT"
	Float  TokenType = "FLOAT"
	String TokenType = "STRING"

	// Operators
	Assign   TokenType = "ASSIGN"
	Plus     TokenType = "+"
	Minus    TokenType = "-"
	Bang     TokenType = "!"
	Asterisk TokenType = "*"
	Slash    TokenType = "/"

	LT TokenType = "<"
	GT TokenType = ">"

	Equal    TokenType = "=="
	NotEqual TokenType = "!="

	// Delimiters
	Comma     TokenType = ","
	Semicolon TokenType = ";"
	Colon     TokenType = ":"
	LParen    TokenType = "("
	RParen    TokenType = ")"
	LBrace    TokenType = "{"
	RBrace    TokenType = "}"
)

var keywords = map[string]TokenType{
	"pkg":    Pkg,
	"fun":    Fun,
	"import": Import,
	"if":     If,
	"else":   Else,
	"elseif": ElseIf,
	"for":    For,
	"pub":    Pub,
	"ret":    Return,
}

const (
	// Keywords
	Pkg    TokenType = "PKG"
	Fun    TokenType = "FUN"
	Import TokenType = "IMPORT"
	If     TokenType = "IF"
	Else   TokenType = "ELSE"
	ElseIf TokenType = "ELSEIF"
	For    TokenType = "FOR"
	Pub    TokenType = "PUB"
	Return TokenType = "RETURN"
)

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return Ident
}
