package codegen

import (
	"compiler/pkg/lexer"
	"compiler/pkg/parse"
	"strings"
	"testing"
)

func TestCodegenBasic(t *testing.T) {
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

::package foo

type doer trait {
	Update(float64)
}
`

	l := lexer.NewLexer(strings.NewReader(input))
	p := parse.NewParser(l)
	file := p.Parse()

	if len(p.Errors()) > 0 {
		t.Fatalf("Parser encountered errors:\n%s", strings.Join(p.Errors(), "\n"))
	}

	g := NewGenerator(file)
	files, err := g.Generate()
	if err != nil {
		t.Fatalf("Codegen failed: %v", err)
	}

	if len(files) != 2 {
		t.Fatalf("expected 2 files generated, got %d", len(files))
	}

	mainContent, ok := files["main.go"]
	if !ok {
		t.Fatalf("missing main.go in output")
	}

	fooContent, ok := files["foo/foo.go"]
	if !ok {
		t.Fatalf("missing foo/foo.go in output")
	}

	t.Logf("--- main.go ---\n%s", mainContent)
	t.Logf("--- foo/foo.go ---\n%s", fooContent)

	// Assertions on mainContent
	if !strings.Contains(mainContent, "package main") {
		t.Error("main.go should declare package main")
	}
	if strings.Contains(mainContent, `"florence_app/foo"`) {
		t.Error("main.go should not import florence_app/foo because it is unused")
	}
	if !strings.Contains(mainContent, `"fmt"`) {
		t.Error("main.go should import fmt")
	}
	if !strings.Contains(mainContent, `"time"`) {
		t.Error("main.go should import time")
	}
	if !strings.Contains(mainContent, "(*it).fps = 60") {
		t.Error("main.go should translate @it.fps to (*it).fps")
	}
	if !strings.Contains(mainContent, "go it.Update(0.16)") {
		t.Error("main.go should translate it.Update(0.16)... to go it.Update(0.16)")
	}
	if !strings.Contains(mainContent, "make(chan int32)") {
		t.Error("main.go should translate NewChannel<int32>() to make(chan int32)")
	}
	if !strings.Contains(mainContent, "ch <- 5") {
		t.Error("main.go should translate 5 -> ch to ch <- 5")
	}
	if !strings.Contains(mainContent, "[]string{\"Ray\", \"Cara\"}") {
		t.Error("main.go should translate [\"Ray\", \"Cara\"] to []string{\"Ray\", \"Cara\"}")
	}
	if !strings.Contains(mainContent, "func (it specialGame[T]) init()") {
		t.Error("main.go should declare init method on specialGame with correct generic receiver")
	}

	// Assertions on fooContent
	if !strings.Contains(fooContent, "package foo") {
		t.Error("foo/foo.go should declare package foo")
	}
	if !strings.Contains(fooContent, "type doer interface {") {
		t.Error("foo/foo.go should declare doer interface")
	}
}
