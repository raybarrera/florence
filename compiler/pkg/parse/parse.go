package parse

import (
	"compiler/pkg/lexer"
	"fmt"
)

type Parser struct {
	tokens []lexer.Tok
	pos    int
	errors []string
}

func NewParser(l *lexer.Lexer) *Parser {
	var tokens []lexer.Tok
	for {
		tok := l.Scan()
		tokens = append(tokens, tok)
		if tok.Type == lexer.EOF {
			break
		}
	}
	return &Parser{
		tokens: tokens,
		pos:    0,
	}
}

func (p *Parser) curTok() lexer.Tok {
	if p.pos >= len(p.tokens) {
		return lexer.Tok{Type: lexer.EOF, Line: len(p.tokens)}
	}
	return p.tokens[p.pos]
}

func (p *Parser) peekTok() lexer.Tok {
	if p.pos+1 >= len(p.tokens) {
		return lexer.Tok{Type: lexer.EOF, Line: len(p.tokens)}
	}
	return p.tokens[p.pos+1]
}

func (p *Parser) advance() {
	if p.pos < len(p.tokens) {
		p.pos++
	}
}

func (p *Parser) check(t lexer.Token) bool {
	return p.curTok().Type == t
}

func (p *Parser) checkPeek(t lexer.Token) bool {
	return p.peekTok().Type == t
}

func (p *Parser) match(t lexer.Token) bool {
	if p.check(t) {
		p.advance()
		return true
	}
	return false
}

func (p *Parser) consume(t lexer.Token, msg string) lexer.Tok {
	if p.check(t) {
		tok := p.curTok()
		p.advance()
		return tok
	}
	p.error(msg)
	return lexer.Tok{Type: lexer.ILLEGAL, Line: p.curTok().Line}
}

func (p *Parser) error(msg string) {
	cur := p.curTok()
	errStr := fmt.Sprintf("Line %d: %s (got %v %q)", cur.Line, msg, cur.Type, cur.Lexeme)
	p.errors = append(p.errors, errStr)
}

func (p *Parser) Errors() []string {
	return p.errors
}

// Parse parses the entire file.
func (p *Parser) Parse() *ProgramFile {
	file := &ProgramFile{
		Positioned: Positioned{Line: 1},
	}

	for !p.check(lexer.EOF) {
		if p.check(lexer.SCOPE) {
			decl := p.parseScopeDecl()
			if decl != nil {
				file.ScopeDecls = append(file.ScopeDecls, decl)
			}
		} else if p.check(lexer.SEMICOLON) {
			p.advance()
		} else {
			p.error("Expected scope declaration ':: program' or ':: package' at top level")
			p.advance()
		}
	}
	return file
}

func (p *Parser) parseScopeDecl() Decl {
	pos := Positioned{Line: p.curTok().Line}
	p.consume(lexer.SCOPE, "Expected '::'")

	isProgram := false
	if p.match(lexer.PROGRAM) {
		isProgram = true
	} else if p.match(lexer.PACKAGE) {
		isProgram = false
	} else {
		p.error("Expected 'program' or 'package' after '::'")
		return nil
	}

	nameTok := p.consume(lexer.IDENT, "Expected identifier after scope keyword")
	name := nameTok.Lexeme

	p.match(lexer.SEMICOLON)

	var decls []Decl
	for !p.check(lexer.SCOPE) && !p.check(lexer.EOF) {
		if p.check(lexer.SEMICOLON) {
			p.advance()
			continue
		}
		decl := p.parseDecl()
		if decl != nil {
			decls = append(decls, decl)
		}
	}

	if isProgram {
		return &ProgramDecl{
			Positioned: pos,
			Name:       name,
			Decls:      decls,
		}
	} else {
		return &PackageDecl{
			Positioned: pos,
			Name:       name,
			Decls:      decls,
		}
	}
}

func (p *Parser) parseDecl() Decl {
	if p.match(lexer.IMPORT) {
		return p.parseImport()
	}
	if p.match(lexer.TYPE) {
		return p.parseTypeDecl()
	}
	if p.check(lexer.FN) {
		return p.parseFuncDecl()
	}
	if p.check(lexer.MUL) || (p.check(lexer.IDENT) && p.checkPeek(lexer.SCOPE)) {
		return p.parseMethodDecl()
	}

	p.error("Expected declaration (import, type, fn, or method)")
	p.advance()
	return nil
}

func (p *Parser) parseImport() Decl {
	pos := Positioned{Line: p.curTok().Line}
	p.consume(lexer.LBRACE, "Expected '{' after import")

	var paths []string
	for !p.check(lexer.RBRACE) && !p.check(lexer.EOF) {
		if p.check(lexer.SEMICOLON) {
			p.advance()
			continue
		}
		tok := p.consume(lexer.STRING, "Expected string literal import path")
		paths = append(paths, tok.Literal)
		p.match(lexer.SEMICOLON)
	}
	p.consume(lexer.RBRACE, "Expected '}' after import list")
	p.match(lexer.SEMICOLON)
	return &ImportDecl{Positioned: pos, Paths: paths}
}

func (p *Parser) parseTypeDecl() Decl {
	pos := Positioned{Line: p.curTok().Line}
	nameTok := p.consume(lexer.IDENT, "Expected type name")
	name := nameTok.Lexeme

	var genParam *GenericParamDecl
	if p.match(lexer.LESS) {
		constraint := p.consume(lexer.IDENT, "Expected constraint trait name").Lexeme
		paramName := p.consume(lexer.IDENT, "Expected generic parameter name").Lexeme
		p.consume(lexer.GREATER, "Expected '>'")
		genParam = &GenericParamDecl{Constraint: constraint, Name: paramName}
	}

	if p.match(lexer.STRUCT) {
		p.consume(lexer.LBRACE, "Expected '{' after struct")
		var fields []Field
		for !p.check(lexer.RBRACE) && !p.check(lexer.EOF) {
			if p.check(lexer.SEMICOLON) {
				p.advance()
				continue
			}
			fType := p.parseType()
			fNameTok := p.consume(lexer.IDENT, "Expected field name")
			fName := fNameTok.Lexeme

			tag := ""
			if p.check(lexer.STRING) {
				tag = p.curTok().Lexeme
				p.advance()
			}
			fields = append(fields, Field{Type: fType, Name: fName, Tag: tag})
			p.match(lexer.SEMICOLON)
		}
		p.consume(lexer.RBRACE, "Expected '}'")
		p.match(lexer.SEMICOLON)

		if genParam != nil {
			p.error("Generics are not supported directly on struct declarations (only on type extensions)")
		}
		return &StructDecl{
			Positioned: pos,
			Name:       name,
			Fields:     fields,
		}
	} else if p.match(lexer.TRAIT) {
		p.consume(lexer.LBRACE, "Expected '{' after trait")
		var methods []MethodProto
		for !p.check(lexer.RBRACE) && !p.check(lexer.EOF) {
			if p.check(lexer.SEMICOLON) {
				p.advance()
				continue
			}
			mName := p.consume(lexer.IDENT, "Expected method name").Lexeme
			p.consume(lexer.LPAREN, "Expected '('")
			var params []Param
			for !p.check(lexer.RPAREN) && !p.check(lexer.EOF) {
				pType := p.parseType()
				pName := ""
				if p.check(lexer.IDENT) && !p.checkPeek(lexer.COMMA) && !p.checkPeek(lexer.RPAREN) {
					pName = p.consume(lexer.IDENT, "").Lexeme
				}
				params = append(params, Param{Type: pType, Name: pName})
				if !p.match(lexer.COMMA) {
					break
				}
			}
			p.consume(lexer.RPAREN, "Expected ')'")
			var retType TypeSpec
			if !p.check(lexer.SEMICOLON) && !p.check(lexer.RBRACE) {
				retType = p.parseType()
			}
			methods = append(methods, MethodProto{
				Name:   mName,
				Params: params,
				Return: retType,
			})
			p.match(lexer.SEMICOLON)
		}
		p.consume(lexer.RBRACE, "Expected '}'")
		p.match(lexer.SEMICOLON)
		return &TraitDecl{
			Positioned: pos,
			Name:       name,
			Methods:    methods,
		}
	} else {
		baseTypeTok := p.consume(lexer.IDENT, "Expected base type name")
		baseType := baseTypeTok.Lexeme

		p.consume(lexer.LBRACE, "Expected '{' for type extension fields")
		var fields []Field
		for !p.check(lexer.RBRACE) && !p.check(lexer.EOF) {
			if p.check(lexer.SEMICOLON) {
				p.advance()
				continue
			}
			fType := p.parseType()
			fName := p.consume(lexer.IDENT, "Expected field name").Lexeme
			tag := ""
			if p.check(lexer.STRING) {
				tag = p.curTok().Lexeme
				p.advance()
			}
			fields = append(fields, Field{Type: fType, Name: fName, Tag: tag})
			p.match(lexer.SEMICOLON)
		}
		p.consume(lexer.RBRACE, "Expected '}'")
		p.match(lexer.SEMICOLON)

		return &TypeAliasDecl{
			Positioned:   pos,
			Name:         name,
			GenericParam: genParam,
			BaseType:     baseType,
			Fields:       fields,
		}
	}
}

func (p *Parser) parseFuncDecl() Decl {
	pos := Positioned{Line: p.curTok().Line}
	p.consume(lexer.FN, "")

	name := p.consume(lexer.IDENT, "Expected function name").Lexeme
	p.consume(lexer.LPAREN, "Expected '('")
	params := p.parseParams()
	p.consume(lexer.RPAREN, "Expected ')'")

	var retType TypeSpec
	if !p.check(lexer.LBRACE) {
		retType = p.parseType()
	}

	body := p.parseBlockStmt()
	return &FuncDecl{
		Positioned: pos,
		Name:       name,
		Params:     params,
		Return:     retType,
		Body:       body,
	}
}

func (p *Parser) parseMethodDecl() Decl {
	pos := Positioned{Line: p.curTok().Line}
	isPointer := false
	if p.match(lexer.MUL) {
		isPointer = true
	}
	rxTok := p.consume(lexer.IDENT, "Expected receiver name")
	receiver := rxTok.Lexeme

	p.consume(lexer.SCOPE, "Expected '::' after receiver")
	p.consume(lexer.FN, "Expected 'fn' in method declaration")

	name := p.consume(lexer.IDENT, "Expected method name").Lexeme
	p.consume(lexer.LPAREN, "Expected '('")
	params := p.parseParams()
	p.consume(lexer.RPAREN, "Expected ')'")

	var retType TypeSpec
	if !p.check(lexer.LBRACE) {
		retType = p.parseType()
	}

	body := p.parseBlockStmt()
	return &MethodDecl{
		Positioned:   pos,
		ReceiverName: receiver,
		IsPointer:    isPointer,
		Name:         name,
		Params:       params,
		Return:       retType,
		Body:         body,
	}
}

func (p *Parser) parseParams() []Param {
	var params []Param
	for !p.check(lexer.RPAREN) && !p.check(lexer.EOF) {
		isVariadic := false
		if p.match(lexer.ELLIPSIS) {
			isVariadic = true
		}
		pType := p.parseType()
		pName := ""
		if p.check(lexer.IDENT) && !p.check(lexer.COMMA) && !p.check(lexer.RPAREN) {
			pName = p.consume(lexer.IDENT, "").Lexeme
		}
		params = append(params, Param{Type: pType, Name: pName, IsVariadic: isVariadic})
		if !p.match(lexer.COMMA) {
			break
		}
	}
	return params
}

// --- Type Spec Parsing ---

func (p *Parser) parseType() TypeSpec {
	pos := Positioned{Line: p.curTok().Line}

	if p.match(lexer.MUL) {
		elem := p.parseType()
		return &PointerType{Positioned: pos, Element: elem}
	}

	if p.match(lexer.LBRACKET) {
		keyOrElem := p.parseType()
		if p.match(lexer.COMMA) {
			valType := p.parseType()
			p.consume(lexer.RBRACKET, "Expected ']' after map value type")
			return &MapType{Positioned: pos, Key: keyOrElem, Value: valType}
		}
		p.consume(lexer.RBRACKET, "Expected ']' after array type")
		return &ArrayType{Positioned: pos, Element: keyOrElem}
	}

	if p.match(lexer.CHAN) {
		p.consume(lexer.LESS, "Expected '<' after chan")
		elem := p.parseType()
		p.consume(lexer.GREATER, "Expected '>' after chan type parameter")
		return &ChanType{Positioned: pos, Element: elem}
	}

	idTok := p.consume(lexer.IDENT, "Expected type name identifier")
	name := idTok.Lexeme
	pkg := ""

	if p.match(lexer.SCOPE) {
		pkg = name
		name = p.consume(lexer.IDENT, "Expected identifier after :: in type path").Lexeme
	}

	if p.match(lexer.LESS) {
		arg := p.parseType()
		p.consume(lexer.GREATER, "Expected '>' after generic argument")
		return &GenericTypeSpec{
			Positioned: pos,
			Name:       name,
			Arg:        arg,
		}
	}

	switch name {
	case "int", "int32", "float64", "string", "bool":
		return &PrimitiveType{Positioned: pos, Name: name}
	default:
		return &IdentType{Positioned: pos, Package: pkg, Name: name}
	}
}

// --- Statement Parsing ---

func (p *Parser) parseStmt() Stmt {
	if p.check(lexer.LBRACE) {
		return p.parseBlockStmt()
	}
	if p.match(lexer.WHILE) {
		return p.parseWhileStmt()
	}
	if p.match(lexer.IF) {
		return p.parseIfStmt()
	}
	if p.match(lexer.RETURN) {
		return p.parseReturnStmt()
	}
	if p.match(lexer.VAR) {
		return p.parseVarDeclStmt()
	}

	expr := p.parseExpr(1, true)
	if expr == nil {
		p.error("Expected expression")
		p.advance()
		return nil
	}

	if p.match(lexer.RARROW) {
		chExpr := p.parseExpr(1, true)
		p.match(lexer.SEMICOLON)
		return &ChanSendStmt{
			Positioned: Positioned{Line: expr.Position()},
			Value:      expr,
			Chan:       chExpr,
		}
	}

	if p.check(lexer.ASSIGN) || p.check(lexer.DEFINE) || p.check(lexer.ADD_ASSIGN) || p.check(lexer.SUB_ASSIGN) || p.check(lexer.MUL_ASSIGN) || p.check(lexer.DIV_ASSIGN) {
		op := p.curTok().Type
		p.advance()
		right := p.parseExpr(1, true)
		p.match(lexer.SEMICOLON)
		return &AssignStmt{
			Positioned: Positioned{Line: expr.Position()},
			Left:       expr,
			Op:         op,
			Right:      right,
		}
	}

	p.match(lexer.SEMICOLON)
	return &ExprStmt{
		Positioned: Positioned{Line: expr.Position()},
		X:          expr,
	}
}

func (p *Parser) parseBlockStmt() *BlockStmt {
	pos := Positioned{Line: p.curTok().Line}
	p.consume(lexer.LBRACE, "Expected '{'")
	var list []Stmt
	for !p.check(lexer.RBRACE) && !p.check(lexer.EOF) {
		if p.check(lexer.SEMICOLON) {
			p.advance()
			continue
		}
		stmt := p.parseStmt()
		if stmt != nil {
			list = append(list, stmt)
		}
	}
	p.consume(lexer.RBRACE, "Expected '}'")
	p.match(lexer.SEMICOLON)
	return &BlockStmt{Positioned: pos, List: list}
}

func (p *Parser) parseWhileStmt() Stmt {
	pos := Positioned{Line: p.curTok().Line}
	cond := p.parseExpr(1, false) // disallow unparenthesized struct literals in while condition
	body := p.parseBlockStmt()
	return &WhileStmt{
		Positioned: pos,
		Cond:       cond,
		Body:       body,
	}
}

func (p *Parser) parseIfStmt() Stmt {
	pos := Positioned{Line: p.curTok().Line}
	cond := p.parseExpr(1, false) // disallow unparenthesized struct literals in if condition
	thenBlock := p.parseBlockStmt()
	var elseStmt Stmt
	if p.match(lexer.ELSE) {
		if p.check(lexer.IF) {
			p.advance()
			elseStmt = p.parseIfStmt()
		} else {
			elseStmt = p.parseBlockStmt()
		}
	}
	return &IfStmt{
		Positioned: pos,
		Cond:       cond,
		Then:       thenBlock,
		Else:       elseStmt,
	}
}

func (p *Parser) parseReturnStmt() Stmt {
	pos := Positioned{Line: p.curTok().Line}
	var value Expr
	if !p.check(lexer.SEMICOLON) && !p.check(lexer.RBRACE) {
		value = p.parseExpr(1, true)
	}
	p.match(lexer.SEMICOLON)
	return &ReturnStmt{
		Positioned: pos,
		Value:      value,
	}
}

func (p *Parser) parseVarDeclStmt() Stmt {
	pos := Positioned{Line: p.curTok().Line}
	vType := p.parseType()
	nameTok := p.consume(lexer.IDENT, "Expected variable name")
	name := nameTok.Lexeme
	p.match(lexer.SEMICOLON)
	return &VarDeclStmt{
		Positioned: pos,
		Type:       vType,
		Name:       name,
	}
}

// --- Expression Parsing ---

func getPrecedence(tok lexer.Token) int {
	switch tok {
	case lexer.LOR:
		return 3
	case lexer.LAND:
		return 4
	case lexer.EQL, lexer.NEQ, lexer.LESS, lexer.GREATER, lexer.LEQ, lexer.GEQ:
		return 5
	case lexer.ADD, lexer.SUB:
		return 6
	case lexer.MUL, lexer.DIV, lexer.MOD:
		return 7
	case lexer.PERIOD, lexer.LBRACKET, lexer.LPAREN, lexer.LBRACE:
		return 9
	default:
		return 0
	}
}

func (p *Parser) isGenericExpr() bool {
	if p.curTok().Type != lexer.IDENT || p.peekTok().Type != lexer.LESS {
		return false
	}
	depth := 1
	for i := p.pos + 2; i < len(p.tokens); i++ {
		tok := p.tokens[i]
		if tok.Type == lexer.LESS {
			depth++
		} else if tok.Type == lexer.GREATER {
			depth--
			if depth == 0 {
				if i+1 < len(p.tokens) {
					next := p.tokens[i+1].Type
					return next == lexer.LPAREN || next == lexer.LBRACE
				}
				return false
			}
		} else if tok.Type == lexer.SEMICOLON || tok.Type == lexer.EOF {
			break
		}
	}
	return false
}

func (p *Parser) isTypePrefix() bool {
	if !p.check(lexer.LBRACKET) {
		return false
	}
	depth := 1
	for i := p.pos + 1; i < len(p.tokens); i++ {
		tok := p.tokens[i]
		if tok.Type == lexer.LBRACKET {
			depth++
		} else if tok.Type == lexer.RBRACKET {
			depth--
			if depth == 0 {
				if i+1 < len(p.tokens) {
					next := p.tokens[i+1].Type
					return next == lexer.IDENT || next == lexer.LBRACE
				}
				return false
			}
		} else if tok.Type == lexer.SEMICOLON || tok.Type == lexer.EOF {
			break
		}
	}
	return false
}

func (p *Parser) parseExpr(precedence int, allowStruct bool) Expr {
	pos := Positioned{Line: p.curTok().Line}
	var left Expr

	if p.isGenericExpr() {
		left = p.parseType()
	} else {
		switch p.curTok().Type {
		case lexer.IDENT:
			name := p.curTok().Lexeme
			p.advance()
			left = &IdentExpr{Positioned: pos, Name: name}
		case lexer.IT:
			p.advance()
			left = &IdentExpr{Positioned: pos, Name: "it"}
		case lexer.INT, lexer.FLOAT, lexer.STRING, lexer.TRUE, lexer.FALSE:
			val := p.curTok().Lexeme
			t := p.curTok().Type
			p.advance()
			left = &LiteralExpr{Positioned: pos, Value: val, Type: t}
		case lexer.AT, lexer.LARROW, lexer.NOT, lexer.SUB:
			op := p.curTok().Type
			p.advance()
			expr := p.parseExpr(10, allowStruct)
			left = &UnaryExpr{Positioned: pos, Op: op, X: expr}
		case lexer.LBRACKET:
			if p.isTypePrefix() {
				left = p.parseType()
				p.consume(lexer.LBRACE, "Expected '{' after map/array initialization type")
				if _, ok := left.(*MapType); ok {
					var pairs []MapInitPair
					for !p.check(lexer.RBRACE) && !p.check(lexer.EOF) {
						key := p.parseExpr(1, true)
						p.consume(lexer.COLON, "Expected ':' in map entry")
						val := p.parseExpr(1, true)
						pairs = append(pairs, MapInitPair{Key: key, Value: val})
						if !p.match(lexer.COMMA) {
							break
						}
					}
					p.consume(lexer.RBRACE, "Expected '}' after map pairs")
					left = &MapInitExpr{Positioned: pos, Type: left.(TypeSpec), Pairs: pairs}
				} else {
					var elements []Expr
					for !p.check(lexer.RBRACE) && !p.check(lexer.EOF) {
						elem := p.parseExpr(1, true)
						elements = append(elements, elem)
						if !p.match(lexer.COMMA) {
							break
						}
					}
					p.consume(lexer.RBRACE, "Expected '}' after array elements")
					left = &ArrayInitExpr{Positioned: pos, Type: left.(TypeSpec), Elements: elements}
				}
			} else {
				p.consume(lexer.LBRACKET, "")
				var elements []Expr
				for !p.check(lexer.RBRACKET) && !p.check(lexer.EOF) {
					elem := p.parseExpr(1, true)
					elements = append(elements, elem)
					if !p.match(lexer.COMMA) {
						break
					}
				}
				p.consume(lexer.RBRACKET, "Expected ']'")
				left = &ArrayInitExpr{Positioned: pos, Type: nil, Elements: elements}
			}
		default:
			return nil
		}
	}

	for {
		prec := getPrecedence(p.curTok().Type)
		if prec < precedence {
			break
		}

		tokType := p.curTok().Type

		// Check for LBRACE with allowStruct
		if tokType == lexer.LBRACE && !allowStruct {
			break
		}

		if tokType == lexer.PERIOD {
			p.advance()
			sel := p.consume(lexer.IDENT, "Expected selector property name").Lexeme
			left = &SelectorExpr{Positioned: pos, X: left, Sel: sel}
		} else if tokType == lexer.LBRACKET {
			p.advance()
			idx := p.parseExpr(1, true)
			p.consume(lexer.RBRACKET, "Expected ']' after index")
			left = &IndexExpr{Positioned: pos, X: left, Index: idx}
		} else if tokType == lexer.LPAREN {
			p.advance()
			var args []Expr
			for !p.check(lexer.RPAREN) && !p.check(lexer.EOF) {
				arg := p.parseExpr(1, true)
				args = append(args, arg)
				if !p.match(lexer.COMMA) {
					break
				}
			}
			p.consume(lexer.RPAREN, "Expected ')' after call arguments")
			isConcurrent := false
			if p.match(lexer.ELLIPSIS) {
				isConcurrent = true
			}
			left = &CallExpr{Positioned: pos, Fun: left, Args: args, IsConcurrent: isConcurrent}
		} else if tokType == lexer.LBRACE {
			p.advance()
			var fields []StructInitField
			for !p.check(lexer.RBRACE) && !p.check(lexer.EOF) {
				fName := p.consume(lexer.IDENT, "Expected struct field name").Lexeme
				p.consume(lexer.COLON, "Expected ':'")
				fVal := p.parseExpr(1, true)
				fields = append(fields, StructInitField{Name: fName, Value: fVal})
				if !p.match(lexer.COMMA) {
					break
				}
			}
			p.consume(lexer.RBRACE, "Expected '}'")
			
			var tSpec TypeSpec
			if id, ok := left.(*IdentExpr); ok {
				tSpec = &IdentType{Positioned: pos, Name: id.Name}
			} else if sel, ok := left.(*SelectorExpr); ok {
				if idX, ok2 := sel.X.(*IdentExpr); ok2 {
					tSpec = &IdentType{Positioned: pos, Package: idX.Name, Name: sel.Sel}
				}
			} else if ts, ok := left.(TypeSpec); ok {
				tSpec = ts
			}

			if tSpec == nil {
				p.error("Invalid type for struct initialization")
				tSpec = &IdentType{Positioned: pos, Name: "unknown"}
			}

			left = &StructInitExpr{
				Positioned: pos,
				Type:       tSpec,
				Fields:     fields,
			}
		} else {
			op := p.curTok().Type
			p.advance()
			right := p.parseExpr(prec+1, allowStruct)
			left = &BinaryExpr{
				Positioned: pos,
				Left:       left,
				Op:         op,
				Right:      right,
			}
		}
	}

	return left
}
