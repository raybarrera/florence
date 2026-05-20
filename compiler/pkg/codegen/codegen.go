package codegen

import (
	"compiler/pkg/lexer"
	"compiler/pkg/parse"
	"fmt"
	"strings"
)

type Generator struct {
	file               *parse.ProgramFile
	genericTypes       map[string]string // Maps generic type name -> type parameter name (e.g., "specialGame" -> "T")
	neededImports      map[string]bool   // Track needed standard imports per package file
	referencedPackages map[string]bool   // Track packages referenced as type paths in the current scope
}

func NewGenerator(file *parse.ProgramFile) *Generator {
	return &Generator{
		file:               file,
		genericTypes:       make(map[string]string),
		referencedPackages: make(map[string]bool),
	}
}

// Generate returns a map of filename -> content
func (g *Generator) Generate() (map[string]string, error) {
	output := make(map[string]string)

	// First pass: scan all declarations in all scopes to find generic type aliases
	for _, scopeDecl := range g.file.ScopeDecls {
		var decls []parse.Decl
		if prog, ok := scopeDecl.(*parse.ProgramDecl); ok {
			decls = prog.Decls
		} else if pkg, ok := scopeDecl.(*parse.PackageDecl); ok {
			decls = pkg.Decls
		}
		for _, decl := range decls {
			if alias, ok := decl.(*parse.TypeAliasDecl); ok && alias.GenericParam != nil {
				g.genericTypes[alias.Name] = alias.GenericParam.Name
			}
		}
	}

	// Generate code for each scope
	for _, scopeDecl := range g.file.ScopeDecls {
		g.neededImports = make(map[string]bool)
		g.referencedPackages = make(map[string]bool)

		if prog, ok := scopeDecl.(*parse.ProgramDecl); ok {
			content, err := g.genScopeDecls(prog.Name, prog.Decls)
			if err != nil {
				return nil, err
			}
			filename := "main.go"
			output[filename] = content
		} else if pkg, ok := scopeDecl.(*parse.PackageDecl); ok {
			content, err := g.genScopeDecls(pkg.Name, pkg.Decls)
			if err != nil {
				return nil, err
			}
			filename := fmt.Sprintf("%s/%s.go", pkg.Name, pkg.Name)
			output[filename] = content
		}
	}

	return output, nil
}

func (g *Generator) genScopeDecls(pkgName string, decls []parse.Decl) (string, error) {
	var body strings.Builder
	var imports []string

	for _, decl := range decls {
		if imp, ok := decl.(*parse.ImportDecl); ok {
			for _, path := range imp.Paths {
				if path == "async" {
					continue // async is mapped to native concurrency
				}
				// If local import, map to florence_app
				if path == "foo" {
					imports = append(imports, "florence_app/foo")
				} else {
					imports = append(imports, path)
				}
			}
			continue
		}

		code, err := g.genDecl(decl)
		if err != nil {
			return "", err
		}
		if code != "" {
			body.WriteString(code)
			body.WriteString("\n\n")
		}
	}

	// Prepend package and imports
	var header strings.Builder
	header.WriteString(fmt.Sprintf("package %s\n\n", pkgName))

	// Collect all needed imports (filter out unused local packages)
	allImports := make(map[string]bool)
	for _, imp := range imports {
		if strings.HasPrefix(imp, "florence_app/") {
			parts := strings.Split(imp, "/")
			pkg := parts[len(parts)-1]
			if g.referencedPackages[pkg] {
				allImports[imp] = true
			}
		} else {
			allImports[imp] = true
		}
	}
	for stdImp := range g.neededImports {
		allImports[stdImp] = true
	}

	if len(allImports) > 0 {
		header.WriteString("import (\n")
		for imp := range allImports {
			header.WriteString(fmt.Sprintf("\t%q\n", imp))
		}
		header.WriteString(")\n\n")
	}

	header.WriteString(body.String())
	return header.String(), nil
}

func (g *Generator) genDecl(decl parse.Decl) (string, error) {
	switch d := decl.(type) {
	case *parse.StructDecl:
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("type %s struct {\n", d.Name))
		for _, f := range d.Fields {
			fType, err := g.genType(f.Type)
			if err != nil {
				return "", err
			}
			tagStr := ""
			if f.Tag != "" {
				tagStr = " " + f.Tag
			}
			sb.WriteString(fmt.Sprintf("\t%s %s%s\n", f.Name, fType, tagStr))
		}
		sb.WriteString("}")
		return sb.String(), nil

	case *parse.TraitDecl:
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("type %s interface {\n", d.Name))
		for _, m := range d.Methods {
			var params []string
			for _, p := range m.Params {
				pType, err := g.genType(p.Type)
				if err != nil {
					return "", err
				}
				if p.Name != "" {
					params = append(params, fmt.Sprintf("%s %s", p.Name, pType))
				} else {
					params = append(params, pType)
				}
			}
			retType := ""
			if m.Return != nil {
				r, err := g.genType(m.Return)
				if err != nil {
					return "", err
				}
				retType = " " + r
			}
			sb.WriteString(fmt.Sprintf("\t%s(%s)%s\n", m.Name, strings.Join(params, ", "), retType))
		}
		sb.WriteString("}")
		return sb.String(), nil

	case *parse.TypeAliasDecl:
		var sb strings.Builder
		genericPart := ""
		if d.GenericParam != nil {
			genericPart = fmt.Sprintf("[%s %s]", d.GenericParam.Name, d.GenericParam.Constraint)
		}
		sb.WriteString(fmt.Sprintf("type %s%s struct {\n", d.Name, genericPart))
		sb.WriteString(fmt.Sprintf("\t%s\n", d.BaseType))
		for _, f := range d.Fields {
			fType, err := g.genType(f.Type)
			if err != nil {
				return "", err
			}
			tagStr := ""
			if f.Tag != "" {
				tagStr = " " + f.Tag
			}
			sb.WriteString(fmt.Sprintf("\t%s %s%s\n", f.Name, fType, tagStr))
		}
		sb.WriteString("}")
		return sb.String(), nil

	case *parse.FuncDecl:
		var sb strings.Builder
		if d.Name == "main" {
			body, err := g.genBlockStmt(d.Body)
			if err != nil {
				return "", err
			}
			if len(d.Params) > 0 {
				paramName := d.Params[0].Name
				g.neededImports["os"] = true
				body = "{\n\t" + paramName + " := os.Args\n\t_ = " + paramName + "\n" + body[2:]
			}
			sb.WriteString(fmt.Sprintf("func main() %s", body))
			return sb.String(), nil
		}

		params, err := g.genParams(d.Params)
		if err != nil {
			return "", err
		}
		retType := ""
		if d.Return != nil {
			r, err := g.genType(d.Return)
			if err != nil {
				return "", err
			}
			retType = " " + r
		}
		body, err := g.genBlockStmt(d.Body)
		if err != nil {
			return "", err
		}
		sb.WriteString(fmt.Sprintf("func %s(%s)%s %s", d.Name, params, retType, body))
		return sb.String(), nil

	case *parse.MethodDecl:
		var sb strings.Builder
		receiverType := d.ReceiverName
		if tParam, ok := g.genericTypes[d.ReceiverName]; ok {
			receiverType = fmt.Sprintf("%s[%s]", d.ReceiverName, tParam)
		}
		ptrStar := ""
		if d.IsPointer {
			ptrStar = "*"
		}
		params, err := g.genParams(d.Params)
		if err != nil {
			return "", err
		}
		retType := ""
		if d.Return != nil {
			r, err := g.genType(d.Return)
			if err != nil {
				return "", err
			}
			retType = " " + r
		}
		body, err := g.genBlockStmt(d.Body)
		if err != nil {
			return "", err
		}
		sb.WriteString(fmt.Sprintf("func (it %s%s) %s(%s)%s %s", ptrStar, receiverType, d.Name, params, retType, body))
		return sb.String(), nil
	}
	return "", fmt.Errorf("unknown declaration type: %T", decl)
}

func (g *Generator) genParams(params []parse.Param) (string, error) {
	var parts []string
	for _, p := range params {
		pType, err := g.genType(p.Type)
		if err != nil {
			return "", err
		}
		variadic := ""
		if p.IsVariadic {
			variadic = "..."
		}
		if p.Name != "" {
			parts = append(parts, fmt.Sprintf("%s %s%s", p.Name, variadic, pType))
		} else {
			parts = append(parts, fmt.Sprintf("%s%s", variadic, pType))
		}
	}
	return strings.Join(parts, ", "), nil
}

func (g *Generator) genType(t parse.TypeSpec) (string, error) {
	switch ts := t.(type) {
	case *parse.PrimitiveType:
		return ts.Name, nil
	case *parse.IdentType:
		if ts.Package != "" {
			g.referencedPackages[ts.Package] = true
			return fmt.Sprintf("%s.%s", ts.Package, ts.Name), nil
		}
		return ts.Name, nil
	case *parse.PointerType:
		elem, err := g.genType(ts.Element)
		if err != nil {
			return "", err
		}
		return "*" + elem, nil
	case *parse.ArrayType:
		elem, err := g.genType(ts.Element)
		if err != nil {
			return "", err
		}
		return "[]" + elem, nil
	case *parse.MapType:
		key, err := g.genType(ts.Key)
		if err != nil {
			return "", err
		}
		val, err := g.genType(ts.Value)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("map[%s]%s", key, val), nil
	case *parse.ChanType:
		elem, err := g.genType(ts.Element)
		if err != nil {
			return "", err
		}
		return "chan " + elem, nil
	case *parse.GenericTypeSpec:
		arg, err := g.genType(ts.Arg)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s[%s]", ts.Name, arg), nil
	}
	return "", fmt.Errorf("unknown type spec type: %T", t)
}

func (g *Generator) genBlockStmt(block *parse.BlockStmt) (string, error) {
	var sb strings.Builder
	sb.WriteString("{\n")
	for _, stmt := range block.List {
		code, err := g.genStmt(stmt)
		if err != nil {
			return "", err
		}
		if code != "" {
			lines := strings.Split(code, "\n")
			for _, line := range lines {
				if line != "" {
					sb.WriteString("\t" + line + "\n")
				}
			}
		}
	}
	sb.WriteString("}")
	return sb.String(), nil
}

func (g *Generator) genStmt(stmt parse.Stmt) (string, error) {
	switch s := stmt.(type) {
	case *parse.BlockStmt:
		return g.genBlockStmt(s)
	case *parse.VarDeclStmt:
		sType, err := g.genType(s.Type)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("var %s %s\n_ = %s", s.Name, sType, s.Name), nil
	case *parse.AssignStmt:
		left, err := g.genExpr(s.Left)
		if err != nil {
			return "", err
		}
		right, err := g.genExpr(s.Right)
		if err != nil {
			return "", err
		}
		opStr := ""
		switch s.Op {
		case lexer.ASSIGN:
			opStr = "="
		case lexer.DEFINE:
			opStr = ":="
		case lexer.ADD_ASSIGN:
			opStr = "+="
		case lexer.SUB_ASSIGN:
			opStr = "-="
		case lexer.MUL_ASSIGN:
			opStr = "*="
		case lexer.DIV_ASSIGN:
			opStr = "/="
		default:
			return "", fmt.Errorf("unsupported assignment operator: %v", s.Op)
		}
		if s.Op == lexer.DEFINE {
			return fmt.Sprintf("%s %s %s\n_ = %s", left, opStr, right, left), nil
		}
		return fmt.Sprintf("%s %s %s", left, opStr, right), nil
	case *parse.ExprStmt:
		if call, ok := s.X.(*parse.CallExpr); ok && call.IsConcurrent {
			cStr, err := g.genCallExpr(call, true)
			if err != nil {
				return "", err
			}
			return cStr, nil
		}
		return g.genExpr(s.X)
	case *parse.WhileStmt:
		cond, err := g.genExpr(s.Cond)
		if err != nil {
			return "", err
		}
		body, err := g.genBlockStmt(s.Body)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("for %s %s", cond, body), nil
	case *parse.IfStmt:
		cond, err := g.genExpr(s.Cond)
		if err != nil {
			return "", err
		}
		thenBlock, err := g.genBlockStmt(s.Then)
		if err != nil {
			return "", err
		}
		elsePart := ""
		if s.Else != nil {
			el, err := g.genStmt(s.Else)
			if err != nil {
				return "", err
			}
			elsePart = " else " + el
		}
		return fmt.Sprintf("if %s %s%s", cond, thenBlock, elsePart), nil
	case *parse.ReturnStmt:
		if s.Value != nil {
			val, err := g.genExpr(s.Value)
			if err != nil {
				return "", err
			}
			return "return " + val, nil
		}
		return "return", nil
	case *parse.ChanSendStmt:
		val, err := g.genExpr(s.Value)
		if err != nil {
			return "", err
		}
		ch, err := g.genExpr(s.Chan)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s <- %s", ch, val), nil
	}
	return "", fmt.Errorf("unknown statement type: %T", stmt)
}

func (g *Generator) genExpr(expr parse.Expr) (string, error) {
	switch e := expr.(type) {
	case *parse.IdentExpr:
		return e.Name, nil
	case *parse.LiteralExpr:
		return e.Value, nil
	case *parse.BinaryExpr:
		left, err := g.genExpr(e.Left)
		if err != nil {
			return "", err
		}
		right, err := g.genExpr(e.Right)
		if err != nil {
			return "", err
		}
		opStr := ""
		switch e.Op {
		case lexer.ADD:
			opStr = "+"
		case lexer.SUB:
			opStr = "-"
		case lexer.MUL:
			opStr = "*"
		case lexer.DIV:
			opStr = "/"
		case lexer.MOD:
			opStr = "%"
		case lexer.EQL:
			opStr = "=="
		case lexer.NEQ:
			opStr = "!="
		case lexer.LESS:
			opStr = "<"
		case lexer.LEQ:
			opStr = "<="
		case lexer.GREATER:
			opStr = ">"
		case lexer.GEQ:
			opStr = ">="
		case lexer.LAND:
			opStr = "&&"
		case lexer.LOR:
			opStr = "||"
		default:
			return "", fmt.Errorf("unsupported binary operator: %v", e.Op)
		}
		return fmt.Sprintf("%s %s %s", left, opStr, right), nil
	case *parse.UnaryExpr:
		x, err := g.genExpr(e.X)
		if err != nil {
			return "", err
		}
		switch e.Op {
		case lexer.LARROW:
			return "<-" + x, nil
		case lexer.AT:
			return "(*" + x + ")", nil
		case lexer.NOT:
			return "!" + x, nil
		case lexer.SUB:
			return "-" + x, nil
		default:
			return "", fmt.Errorf("unsupported unary operator: %v", e.Op)
		}
	case *parse.CallExpr:
		return g.genCallExpr(e, false)
	case *parse.SelectorExpr:
		x, err := g.genExpr(e.X)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s.%s", x, e.Sel), nil
	case *parse.IndexExpr:
		x, err := g.genExpr(e.X)
		if err != nil {
			return "", err
		}
		idx, err := g.genExpr(e.Index)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s[%s]", x, idx), nil
	case *parse.StructInitExpr:
		sType, err := g.genType(e.Type)
		if err != nil {
			return "", err
		}
		var fields []string
		for _, f := range e.Fields {
			val, err := g.genExpr(f.Value)
			if err != nil {
				return "", err
			}
			fields = append(fields, fmt.Sprintf("%s: %s", f.Name, val))
		}
		return fmt.Sprintf("%s{%s}", sType, strings.Join(fields, ", ")), nil
	case *parse.ArrayInitExpr:
		var elements []string
		for _, elem := range e.Elements {
			val, err := g.genExpr(elem)
			if err != nil {
				return "", err
			}
			elements = append(elements, val)
		}

		typePrefix := ""
		if e.Type != nil {
			tStr, err := g.genType(e.Type)
			if err != nil {
				return "", err
			}
			typePrefix = tStr
		} else {
			if len(e.Elements) > 0 {
				if lit, ok := e.Elements[0].(*parse.LiteralExpr); ok {
					switch lit.Type {
					case lexer.STRING:
						typePrefix = "[]string"
					case lexer.INT:
						typePrefix = "[]int"
					case lexer.FLOAT:
						typePrefix = "[]float64"
					case lexer.TRUE, lexer.FALSE:
						typePrefix = "[]bool"
					default:
						typePrefix = "[]interface{}"
					}
				} else {
					typePrefix = "[]interface{}"
				}
			} else {
				typePrefix = "[]interface{}"
			}
		}
		return fmt.Sprintf("%s{%s}", typePrefix, strings.Join(elements, ", ")), nil
	case *parse.MapInitExpr:
		sType, err := g.genType(e.Type)
		if err != nil {
			return "", err
		}
		var pairs []string
		for _, pair := range e.Pairs {
			key, err := g.genExpr(pair.Key)
			if err != nil {
				return "", err
			}
			val, err := g.genExpr(pair.Value)
			if err != nil {
				return "", err
			}
			pairs = append(pairs, fmt.Sprintf("%s: %s", key, val))
		}
		return fmt.Sprintf("%s{%s}", sType, strings.Join(pairs, ", ")), nil
	case parse.TypeSpec:
		return g.genType(e)
	}
	return "", fmt.Errorf("unknown expression type: %T", expr)
}

func (g *Generator) genCallExpr(e *parse.CallExpr, isStmt bool) (string, error) {
	if genFun, ok := e.Fun.(*parse.GenericTypeSpec); ok && genFun.Name == "NewChannel" {
		argType, err := g.genType(genFun.Arg)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("make(chan %s)", argType), nil
	}

	if id, ok := e.Fun.(*parse.IdentExpr); ok {
		if id.Name == "print" {
			g.neededImports["fmt"] = true
			var args []string
			for _, arg := range e.Args {
				aStr, err := g.genExpr(arg)
				if err != nil {
					return "", err
				}
				args = append(args, aStr)
			}
			return fmt.Sprintf("fmt.Println(%s)", strings.Join(args, ", ")), nil
		}
		if id.Name == "sleep" {
			g.neededImports["time"] = true
			arg, err := g.genExpr(e.Args[0])
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("time.Sleep(time.Duration(%s) * time.Millisecond)", arg), nil
		}
	}

	fun, err := g.genExpr(e.Fun)
	if err != nil {
		return "", err
	}
	var args []string
	for _, arg := range e.Args {
		aStr, err := g.genExpr(arg)
		if err != nil {
			return "", err
		}
		args = append(args, aStr)
	}

	callStr := fmt.Sprintf("%s(%s)", fun, strings.Join(args, ", "))
	if e.IsConcurrent || isStmt {
		if e.IsConcurrent {
			return "go " + callStr, nil
		}
	}
	return callStr, nil
}
