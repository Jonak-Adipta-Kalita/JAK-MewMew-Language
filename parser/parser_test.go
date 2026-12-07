package parser

import (
	"os"
	"testing"

	"github.com/Jonak-Adipta-Kalita/JAK-MewMew-Language/ast"
	"github.com/Jonak-Adipta-Kalita/JAK-MewMew-Language/lexer"
)

func checkParserErrors(t *testing.T, p *Parser) {
	errors := p.Errors()
	if len(errors) == 0 {
		return
	}

	t.Errorf("parser has %d errors", len(errors))

	for _, msg := range errors {
		t.Errorf("parser error: %q", msg)
	}

	t.FailNow()
}

func TestDeclarationStatement(t *testing.T) {
	data, err := os.ReadFile("parser_test/declaration.mew")
	if err != nil {
		t.Fatalf("could not read parser_test/declaration.mew: %v", err)
	}

	input := string(data)

	l := lexer.New(input)
	p := New(l)

	program := p.ParseProgram()
	checkParserErrors(t, p)
	if program == nil {
		t.Fatalf("ParseProgram() returned nil")
	}

	if len(program.Statements) != 4 {
		t.Fatalf("program.Statements does not contain 4 statements. got=%d",
			len(program.Statements))
	}

	tests := []struct {
		expectedIdentifier string
		expectedKeyword    string
		expectedConstant   bool
	}{
		{"x", "kit", false},
		{"y", "kit", false},
		{"foobar", "cat", true},
		{"PI", "cat", true},
	}

	for i, tt := range tests {
		stmt := program.Statements[i]
		if !testDeclarationStatment(t, stmt, tt.expectedIdentifier, tt.expectedKeyword, tt.expectedConstant) {
			return
		}
	}
}

func testDeclarationStatment(t *testing.T, s ast.Statement, name, keyword string, constant bool) bool {
	if s.TokenLiteral() != keyword {
		t.Errorf("s.TokenLiteral not '%s'. got=%q", keyword, s.TokenLiteral())
		return false
	}

	declStmt, ok := s.(*ast.DeclarationStatment)
	if !ok {
		t.Errorf("s not *ast.DeclStatement. got=%T", s)
		return false
	}

	if declStmt.Name.Value != name {
		t.Errorf("declStmt.Name.Value not '%s'. got=%s", name, declStmt.Name.Value)
		return false
	}

	if declStmt.Name.TokenLiteral() != name {
		t.Errorf("declStmt.Name.TokenLiteral() not '%s'. got=%s",
			name, declStmt.Name.TokenLiteral())
		return false
	}

	if declStmt.Constant != constant {
		t.Errorf("declStmt.Constant not %t. got=%t", constant, declStmt.Constant)
		return false
	}

	return true
}

func TestKnockStatements(t *testing.T) {
	data, err := os.ReadFile("parser_test/knock.mew")
	if err != nil {
		t.Fatalf("could not read parser_test/knock.mew: %v", err)
	}

	input := string(data)

	l := lexer.New(input)
	p := New(l)

	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 3 {
		t.Fatalf("program.Statements does not contain 3 statements. got=%d",
			len(program.Statements))
	}

	for _, stmt := range program.Statements {
		knockStmt, ok := stmt.(*ast.KnockStatement)
		if !ok {
			t.Errorf("stmt not *ast.KnockStatement. got=%T", stmt)
			continue
		}
		if knockStmt.TokenLiteral() != "knock" {
			t.Errorf("knockStmt.TokenLiteral not 'knock', got %q",
				knockStmt.TokenLiteral())
		}
	}
}
