package ast

import "github.com/Jonak-Adipta-Kalita/JAK-MewMew-Language/token"

type Node interface {
	TokenLiteral() string
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

type Program struct {
	Statements []Statement
}

func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	} else {
		return ""
	}
}

type DeclarationStatment struct {
	Token    token.Token
	Name     *Identifier
	Value    Expression
	Constant bool
}

func (ks *DeclarationStatment) statementNode()       {}
func (ks *DeclarationStatment) TokenLiteral() string { return ks.Token.Literal }

type Identifier struct {
	Token token.Token
	Value string
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }

type KnockStatement struct {
	Token       token.Token
	ReturnValue Expression
}

func (rs *KnockStatement) statementNode()       {}
func (rs *KnockStatement) TokenLiteral() string { return rs.Token.Literal }
