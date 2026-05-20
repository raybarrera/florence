package parse

import (
	"compiler/pkg/lexer"
	"strings"
	"testing"
)

func TestParserBasic(t *testing.T) {
	input := `:: program main

import {
	"async"
	"foo"
}

type rules trait {
	apply()
}

type game struct {
	int fps ` + "`" + `some data` + "`" + `
}

type fpsGame game {}

type specialGame<rules T> game {
	T gameRules
}

specialGame :: fn init() {
	it.gameRules.apply()
}

type specialRules struct {}

specialRules :: fn apply(){
	print("rules applied.")
}

*game :: fn start () {
	@it.fps = 60
	it.Update(0.16)...
}

game :: fn setFps (int newFps) {
	it.fps = newFps
	it.start()
}

game :: fn Update (float64 deltaTime) {
	while true {
		return 
	}
}

fn main (...string argv) {
	c := NewChannel<int32>()
	g := game{}
	g.start()...
	slowOp(c)...
	i := <- c
	print(i)
}

fn slowOp(chan<int32> ch) {
	sleep(10)
	5 -> ch
}

fn arrayOfNames() {
	var [string] names
	names = ["Ray", "Cara"]
}
`

	l := lexer.NewLexer(strings.NewReader(input))
	p := NewParser(l)
	file := p.Parse()

	if len(p.Errors()) > 0 {
		t.Fatalf("Parser encountered errors:\n%s", strings.Join(p.Errors(), "\n"))
	}

	if len(file.ScopeDecls) != 1 {
		t.Fatalf("expected 1 scope decl, got %d", len(file.ScopeDecls))
	}

	prog, ok := file.ScopeDecls[0].(*ProgramDecl)
	if !ok {
		t.Fatalf("expected first scope to be ProgramDecl")
	}

	if prog.Name != "main" {
		t.Errorf("expected program name 'main', got %q", prog.Name)
	}

	// We expect multiple top-level declarations:
	// 1. ImportDecl
	// 2. TraitDecl (rules)
	// 3. StructDecl (game)
	// 4. TypeAliasDecl (fpsGame)
	// 5. TypeAliasDecl (specialGame)
	// 6. MethodDecl (specialGame :: fn init)
	// 7. StructDecl (specialRules)
	// 8. MethodDecl (specialRules :: fn apply)
	// 9. MethodDecl (*game :: fn start)
	// 10. MethodDecl (game :: fn setFps)
	// 11. MethodDecl (game :: fn Update)
	// 12. FuncDecl (fn main)
	// 13. FuncDecl (fn slowOp)
	// 14. FuncDecl (fn arrayOfNames)
	expectedDeclsCount := 14
	if len(prog.Decls) != expectedDeclsCount {
		t.Errorf("expected %d declarations, got %d", expectedDeclsCount, len(prog.Decls))
	}

	// Let's print out what was parsed to verify:
	for i, d := range prog.Decls {
		t.Logf("[%d] Decl type: %T", i, d)
	}
}
