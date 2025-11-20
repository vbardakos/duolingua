package tokenizer

type TokenType string

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	IDENT  = "IDENT"
	INT    = "INT"
	FLOAT  = "FLOAT"
	STRING = "STRING"

	ASSIGN       = "="
	PLUS         = "+"
	PLUSPLUS     = "++"
	COMMA        = ","
	COLON        = ":"
	SEMICOLON    = ";"
	LPAREN       = "("
	RPAREN       = ")"
	LBRACE       = "["
	RBRACE       = "]"
	LCURLY       = "{"
	RCURLY       = "}"
	ARROW        = "->"
	COMPOSE      = ">>"
	QUESTION     = "?"
	NULLCOALESCE = "??"

	// Keywords
	TYPE      = "type"
	VIEW      = "view"
	DUALVIEW  = "dualview"
	REALM     = "realm"
	USE       = "use"
	PARAM     = "param"
	STATE     = "state"
	INIT      = "init"
	RESET     = "reset"
	FINALIZE  = "finalize"
	RECEIVE   = "receive"
	EMIT      = "emit"
	YIELD     = "yield"
	SELECT    = "select"
	DERIVE    = "derive"
	UPDATE    = "update"
	GUARD     = "guard"
	OTHERWISE = "otherwise"
	ERROR     = "error"
	COMPOSEKW = "compose"
	WHERE     = "where"
	DEPENDS   = "depends"
	MATCH     = "match"
	SOURCES   = "sources"
	GENERATE  = "generate"
	REFLECT   = "reflect"
	CONNECT   = "connect"
	FEED      = "feed"
)

type Token struct {
	Type TokenType
	Lit  string
}

func newToken(tt TokenType, chr byte) Token {
	return Token{Type: tt, Lit: string(chr)}
}

func lookupIdentifier(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}

// Lookup Table
var keywords = map[string]TokenType{
	"type":      TYPE,
	"view":      VIEW,
	"dualview":  DUALVIEW,
	"realm":     REALM,
	"use":       USE,
	"param":     PARAM,
	"state":     STATE,
	"init":      INIT,
	"reset":     RESET,
	"finalize":  FINALIZE,
	"receive":   RECEIVE,
	"emit":      EMIT,
	"yield":     YIELD,
	"select":    SELECT,
	"derive":    DERIVE,
	"update":    UPDATE,
	"guard":     GUARD,
	"otherwise": OTHERWISE,
	"error":     ERROR,
	"compose":   COMPOSEKW,
	"where":     WHERE,
	"depends":   DEPENDS,
	"match":     MATCH,
	"sources":   SOURCES,
	"generate":  GENERATE,
	"reflect":   REFLECT,
	"connect":   CONNECT,
	"feed":      FEED,
}
