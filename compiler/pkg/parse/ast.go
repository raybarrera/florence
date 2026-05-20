package parse

import "compiler/pkg/lexer"

// Node represents any node in the AST.
type Node interface {
	Position() int
}

// Decl represents a top-level declaration.
type Decl interface {
	Node
	declNode()
}

// Stmt represents a statement.
type Stmt interface {
	Node
	stmtNode()
}

// Expr represents an expression.
type Expr interface {
	Node
	exprNode()
}

// TypeSpec represents a type signature.
type TypeSpec interface {
	Expr
	typeSpecNode()
}

// Base AST positions (simulated by line number for simple errors)
type Positioned struct {
	Line int
}

func (p Positioned) Position() int {
	return p.Line
}

// ProgramFile represents the entire file.
type ProgramFile struct {
	Positioned
	ScopeDecls []Decl // ProgramDecl or PackageDecl
}

// ProgramDecl represents :: program <name>
type ProgramDecl struct {
	Positioned
	Name  string
	Decls []Decl
}

func (d *ProgramDecl) declNode() {}

// PackageDecl represents :: package <name>
type PackageDecl struct {
	Positioned
	Name  string
	Decls []Decl
}

func (d *PackageDecl) declNode() {}

// ImportDecl represents import { "foo" "bar" }
type ImportDecl struct {
	Positioned
	Paths []string
}

func (d *ImportDecl) declNode() {}

// Field represents a struct field definition: Type Name `tag`
type Field struct {
	Type TypeSpec
	Name string
	Tag  string
}

// StructDecl represents type Name struct { Fields }
type StructDecl struct {
	Positioned
	Name   string
	Fields []Field
}

func (d *StructDecl) declNode() {}

// TypeAliasDecl represents type fpsGame game {} or type specialGame<rules T> game { T gameRules }
type TypeAliasDecl struct {
	Positioned
	Name         string
	GenericParam *GenericParamDecl // optional: rules T
	BaseType     string            // parent type, e.g. "game"
	Fields       []Field           // additional fields in {}
}

func (d *TypeAliasDecl) declNode() {}

type GenericParamDecl struct {
	Constraint string // e.g. "rules"
	Name       string // e.g. "T"
}

// MethodProto represents a trait method signature
type MethodProto struct {
	Name   string
	Params []Param
	Return TypeSpec // nil if void
}

// TraitDecl represents type rules trait { apply() }
type TraitDecl struct {
	Positioned
	Name    string
	Methods []MethodProto
}

func (d *TraitDecl) declNode() {}

// Param represents a parameter: Type Name (e.g. float64 deltaTime, ...string argv)
type Param struct {
	Type       TypeSpec
	Name       string
	IsVariadic bool // e.g. ...string
}

// FuncDecl represents fn Name(Params) Return { Body }
type FuncDecl struct {
	Positioned
	Name   string
	Params []Param
	Return TypeSpec // nil if void
	Body   *BlockStmt
}

func (d *FuncDecl) declNode() {}

// MethodDecl represents *game :: fn start() { ... } or game :: fn setFps(int newFps) { ... }
type MethodDecl struct {
	Positioned
	ReceiverName string // e.g. "game"
	IsPointer    bool   // true if receiver starts with *
	Name         string
	Params       []Param
	Return       TypeSpec // nil if void
	Body         *BlockStmt
}

func (d *MethodDecl) declNode() {}

// --- Type Specs ---

type PrimitiveType struct {
	Positioned
	Name string // int, float64, string, bool, etc.
}

func (t *PrimitiveType) typeSpecNode() {}
func (t *PrimitiveType) exprNode()     {}

type IdentType struct {
	Positioned
	Package string // optional package name, e.g. "foo" in foo::doer
	Name    string
}

func (t *IdentType) typeSpecNode() {}
func (t *IdentType) exprNode()     {}

type PointerType struct {
	Positioned
	Element TypeSpec
}

func (t *PointerType) typeSpecNode() {}
func (t *PointerType) exprNode()     {}

type ArrayType struct {
	Positioned
	Element TypeSpec
}

func (t *ArrayType) typeSpecNode() {}
func (t *ArrayType) exprNode()     {}

type MapType struct {
	Positioned
	Key   TypeSpec
	Value TypeSpec
}

func (t *MapType) typeSpecNode() {}
func (t *MapType) exprNode()     {}

type ChanType struct {
	Positioned
	Element TypeSpec
}

func (t *ChanType) typeSpecNode() {}
func (t *ChanType) exprNode()     {}

type GenericTypeSpec struct {
	Positioned
	Name string   // e.g. "specialGame"
	Arg  TypeSpec // e.g. "specialRules"
}

func (t *GenericTypeSpec) typeSpecNode() {}
func (t *GenericTypeSpec) exprNode()     {}

// --- Statements ---

type BlockStmt struct {
	Positioned
	List []Stmt
}

func (s *BlockStmt) stmtNode() {}

type VarDeclStmt struct {
	Positioned
	Type TypeSpec
	Name string
}

func (s *VarDeclStmt) stmtNode() {}

type AssignStmt struct {
	Positioned
	Left  Expr
	Op    lexer.Token // ASSIGN (=), DEFINE (:=), ADD_ASSIGN (+=), etc.
	Right Expr
}

func (s *AssignStmt) stmtNode() {}

type ExprStmt struct {
	Positioned
	X Expr
}

func (s *ExprStmt) stmtNode() {}

type WhileStmt struct {
	Positioned
	Cond Expr
	Body *BlockStmt
}

func (s *WhileStmt) stmtNode() {}

type IfStmt struct {
	Positioned
	Cond Expr
	Then *BlockStmt
	Else Stmt // block or another IfStmt
}

func (s *IfStmt) stmtNode() {}

type ReturnStmt struct {
	Positioned
	Value Expr // nil if void
}

func (s *ReturnStmt) stmtNode() {}

type ChanSendStmt struct {
	Positioned
	Value Expr
	Chan  Expr
}

func (s *ChanSendStmt) stmtNode() {}

// --- Expressions ---

type IdentExpr struct {
	Positioned
	Name string
}

func (e *IdentExpr) exprNode() {}

type LiteralExpr struct {
	Positioned
	Value string
	Type  lexer.Token // INT, FLOAT, STRING, TRUE, FALSE
}

func (e *LiteralExpr) exprNode() {}

type BinaryExpr struct {
	Positioned
	Left  Expr
	Op    lexer.Token // ADD, SUB, etc.
	Right Expr
}

func (e *BinaryExpr) exprNode() {}

type UnaryExpr struct {
	Positioned
	Op   lexer.Token // LARROW (<-), AT (@), NOT (!)
	X    Expr
}

func (e *UnaryExpr) exprNode() {}

type CallExpr struct {
	Positioned
	Fun          Expr
	Args         []Expr
	IsConcurrent bool // true if followed by ...
}

func (e *CallExpr) exprNode() {}

type SelectorExpr struct {
	Positioned
	X   Expr
	Sel string
}

func (e *SelectorExpr) exprNode() {}

type IndexExpr struct {
	Positioned
	X     Expr
	Index Expr
}

func (e *IndexExpr) exprNode() {}

type StructInitField struct {
	Name  string
	Value Expr
}

type StructInitExpr struct {
	Positioned
	Type   TypeSpec
	Fields []StructInitField
}

func (e *StructInitExpr) exprNode() {}

type ArrayInitExpr struct {
	Positioned
	Type     TypeSpec
	Elements []Expr
}

func (e *ArrayInitExpr) exprNode() {}

type MapInitPair struct {
	Key   Expr
	Value Expr
}

type MapInitExpr struct {
	Positioned
	Type  TypeSpec
	Pairs []MapInitPair
}

func (e *MapInitExpr) exprNode() {}
