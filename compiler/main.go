package main

import (
	"compiler/pkg/codegen"
	"compiler/pkg/lexer"
	"compiler/pkg/parse"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: florence <input_file.florence> [output_file.wasm]")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := "main.wasm"
	if len(os.Args) >= 3 {
		outputFile = os.Args[2]
	}

	// Make sure outputFile is absolute so we can write it from the build directory
	absOutputFile, err := filepath.Abs(outputFile)
	if err != nil {
		fmt.Printf("Error getting absolute path for output file: %v\n", err)
		os.Exit(1)
	}

	// 1. Read input file
	inputBytes, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		os.Exit(1)
	}

	// 2. Parse source
	l := lexer.NewLexer(strings.NewReader(string(inputBytes)))
	p := parse.NewParser(l)
	file := p.Parse()

	if len(p.Errors()) > 0 {
		fmt.Println("Parsing errors occurred:")
		for _, errMsg := range p.Errors() {
			fmt.Printf("  %s\n", errMsg)
		}
		os.Exit(1)
	}

	// 3. Generate Go code
	g := codegen.NewGenerator(file)
	goFiles, err := g.Generate()
	if err != nil {
		fmt.Printf("Code generation error: %v\n", err)
		os.Exit(1)
	}

	// 4. Write Go files to a temporary build directory in workspace
	tmpBuildDir := "./.florence_build_tmp"
	err = os.MkdirAll(tmpBuildDir, 0755)
	if err != nil {
		fmt.Printf("Error creating temporary build directory: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		// Clean up tmp directory
		os.RemoveAll(tmpBuildDir)
	}()

	for relPath, content := range goFiles {
		fullPath := filepath.Join(tmpBuildDir, relPath)
		dir := filepath.Dir(fullPath)
		err = os.MkdirAll(dir, 0755)
		if err != nil {
			fmt.Printf("Error creating directory %s: %v\n", dir, err)
			os.Exit(1)
		}
		err = os.WriteFile(fullPath, []byte(content), 0644)
		if err != nil {
			fmt.Printf("Error writing file %s: %v\n", fullPath, err)
			os.Exit(1)
		}
	}

	// 5. Initialize Go module in the temporary directory
	goModContent := "module florence_app\n\ngo 1.21\n"
	err = os.WriteFile(filepath.Join(tmpBuildDir, "go.mod"), []byte(goModContent), 0644)
	if err != nil {
		fmt.Printf("Error writing go.mod: %v\n", err)
		os.Exit(1)
	}

	// 6. Run go build targeting wasip1/wasm
	cmd := exec.Command("go", "build", "-o", absOutputFile, "main.go")
	cmd.Dir = tmpBuildDir
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("Go WASM build failed:\n%s\nError: %v\n", string(output), err)
		os.Exit(1)
	}

	fmt.Printf("Compilation successful! Output saved to: %s\n", absOutputFile)
}
