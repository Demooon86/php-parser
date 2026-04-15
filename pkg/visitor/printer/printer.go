package printer

import (
	"bytes"
	"io"

	"github.com/Demooon86/php-parser/pkg/ast"
	"github.com/Demooon86/php-parser/pkg/token"
)

type printerState int

const (
	PrinterStateHTML printerState = iota
	PrinterStatePHP
)

type Printer struct {
	output io.Writer
	state  printerState
	last   []byte
}

func NewPrinter(output io.Writer) *Printer {
	return &Printer{
		output: output,
	}
}

func (p *Printer) WithState(state printerState) *Printer {
	p.state = state
	return p
}

func isValidVarName(r byte) bool {
	return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r >= 0x80
}

func (p *Printer) write(b []byte) {
	if len(b) == 0 {
		return
	}

	if p.state == PrinterStateHTML {
		if !bytes.HasPrefix(b, []byte("<?")) {
			p.output.Write([]byte("<?php "))
		}
		p.state = PrinterStatePHP
	}

	if p.last != nil && isValidVarName(p.last[len(p.last)-1]) && isValidVarName(b[0]) {
		p.output.Write([]byte(" "))
	}

	p.last = b
	p.output.Write(b)
}

func (p *Printer) printNode(n ast.Vertex) {
	if n != nil {
		n.Accept(p)
	}
}

func (p *Printer) printList(list []ast.Vertex) {
	for _, nn := range list {
		p.printNode(nn)
	}
}

func (p *Printer) printSeparatedList(list []ast.Vertex, separators []*token.Token, defaultSeparator []byte) {
	for k, nn := range list {
		p.printNode(nn)
		if k < len(separators) {
			p.printToken(separators[k], defaultSeparator)
		} else if k < len(list)-1 {
			p.write(defaultSeparator)
		}
	}
}

func (p *Printer) printToken(t *token.Token, def []byte) {
	if t == nil && def == nil {
		return
	}

	if t == nil {
		p.write(def)
		return
	}

	for _, ff := range t.FreeFloating {
		p.write(ff.Value)

		// I believe doc comments have their newlines trimmed during parsing,
		// Causing the output to look weird (like: "*/function" for example).
		// Lets add a newline for now, as most doc comments are followed by a
		// newline anyways.
		if ff.ID == token.T_DOC_COMMENT {
			p.write([]byte("\n"))

			// Add indentation based on the indentation of the comment.
			if len(ff.Value) > 4 {
				for i := len(ff.Value) - 4; ff.Value[i] == ' '; i-- {
					p.write([]byte(" "))
				}
			}
		}
	}
	p.write(t.Value)
}

func (p *Printer) ifNode(n ast.Vertex, val []byte) []byte {
	if n == nil {
		return nil
	}

	return val
}

func (p *Printer) ifNodeList(n []ast.Vertex, val []byte) []byte {
	if n == nil {
		return nil
	}

	return val
}

func (p *Printer) ifNotNodeList(n []ast.Vertex, val []byte) []byte {
	if n != nil {
		return nil
	}

	return val
}

func (p *Printer) ifToken(t *token.Token, true []byte, false []byte) []byte {
	if t == nil {
		return false
	}

	return true
}

func (p *Printer) ifNotToken(t *token.Token, val []byte) []byte {
	if t != nil {
		return nil
	}

	return val
}

func (p *Printer) Root(n *ast.Root) {
	p.printList(n.Stmts)
	p.printToken(n.EndTkn, nil)
}

func (p *Printer) Nullable(n *ast.Nullable) {
	p.printToken(n.QuestionTkn, []byte("?"))
	p.printNode(n.Expr)
}

func (p *Printer) Parameter(n *ast.Parameter) {
	p.printList(n.AttrGroups)
	p.printList(n.Modifiers)
	p.printNode(n.Type)
	p.printToken(n.AmpersandTkn, nil)
	p.printToken(n.VariadicTkn, nil)
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, p.ifNode(n.DefaultValue, []byte("=")))
	p.printNode(n.DefaultValue)
}

func (p *Printer) Identifier(n *ast.Identifier) {
	p.printToken(n.IdentifierTkn, n.Value)
}

func (p *Printer) Argument(n *ast.Argument) {
	p.printNode(n.Name)
	p.printToken(n.ColonTkn, nil)
	p.printToken(n.VariadicTkn, nil)
	p.printToken(n.AmpersandTkn, nil)
	p.printNode(n.Expr)
}

func (p *Printer) MatchArm(n *ast.MatchArm) {
	p.printToken(n.DefaultTkn, nil)
	p.printToken(n.DefaultCommaTkn, nil)
	p.printSeparatedList(n.Exprs, n.SeparatorTkns, []byte(","))
	p.printToken(n.DoubleArrowTkn, []byte("=>"))
	p.printNode(n.ReturnExpr)
}

func (p *Printer) Union(n *ast.Union) {
	p.printSeparatedList(n.Types, n.SeparatorTkns, []byte("|"))
}

func (p *Printer) Intersection(n *ast.Intersection) {
	p.printSeparatedList(n.Types, n.SeparatorTkns, []byte("&"))
}

func (p *Printer) Attribute(n *ast.Attribute) {
	p.printNode(n.Name)
	p.printToken(n.OpenParenthesisTkn, p.ifNodeList(n.Args, []byte("(")))
	p.printSeparatedList(n.Args, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseParenthesisTkn, p.ifNodeList(n.Args, []byte(")")))
}

func (p *Printer) AttributeGroup(n *ast.AttributeGroup) {
	p.printToken(n.OpenAttributeTkn, []byte("#["))
	p.printSeparatedList(n.Attrs, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseAttributeTkn, []byte("]"))
}

func (p *Printer) StmtBreak(n *ast.StmtBreak) {
	p.printToken(n.BreakTkn, []byte("break"))
	p.printNode(n.Expr)
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtCase(n *ast.StmtCase) {
	p.printToken(n.CaseTkn, []byte("case"))
	p.printNode(n.Cond)
	p.printToken(n.CaseSeparatorTkn, []byte(":"))
	p.printList(n.Stmts)
}

func (p *Printer) StmtCatch(n *ast.StmtCatch) {
	p.printToken(n.CatchTkn, []byte("catch"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printSeparatedList(n.Types, n.SeparatorTkns, []byte("|"))
	p.printNode(n.Var)
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	p.printList(n.Stmts)
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
}

func (p *Printer) StmtClass(n *ast.StmtClass) {
	p.printList(n.AttrGroups)
	p.printList(n.Modifiers)
	p.printToken(n.ClassTkn, []byte("class"))
	p.printNode(n.Name)
	p.printToken(n.OpenParenthesisTkn, p.ifNodeList(n.Args, []byte("(")))
	p.printSeparatedList(n.Args, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseParenthesisTkn, p.ifNodeList(n.Args, []byte(")")))
	p.printToken(n.ExtendsTkn, p.ifNode(n.Extends, []byte("extends")))
	p.printNode(n.Extends)
	p.printToken(n.ImplementsTkn, p.ifNodeList(n.Implements, []byte("implements")))
	p.printSeparatedList(n.Implements, n.ImplementsSeparatorTkns, []byte(","))
	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	p.printList(n.Stmts)
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
}

func (p *Printer) StmtEnum(n *ast.StmtEnum) {
	p.printList(n.AttrGroups)
	p.printToken(n.EnumTkn, []byte("enum"))
	p.printNode(n.Name)
	p.printToken(n.ColonTkn, nil)
	p.printNode(n.Type)
	p.printToken(n.ImplementsTkn, p.ifNodeList(n.Implements, []byte("implements")))
	p.printSeparatedList(n.Implements, n.ImplementsSeparatorTkns, []byte(","))
	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	p.printList(n.Stmts)
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
}

func (p *Printer) EnumCase(n *ast.EnumCase) {
	p.printList(n.AttrGroups)
	p.printToken(n.CaseTkn, []byte("case"))
	p.printNode(n.Name)
	p.printToken(n.EqualTkn, nil)
	p.printNode(n.Expr)
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtClassConstList(n *ast.StmtClassConstList) {
	p.printList(n.AttrGroups)
	p.printList(n.Modifiers)
	p.printToken(n.ConstTkn, []byte("const"))
	p.printSeparatedList(n.Consts, n.SeparatorTkns, []byte(","))
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtClassMethod(n *ast.StmtClassMethod) {
	p.printList(n.AttrGroups)
	p.printList(n.Modifiers)
	p.printToken(n.FunctionTkn, []byte("function"))
	p.printToken(n.AmpersandTkn, nil)
	p.printNode(n.Name)
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printSeparatedList(n.Params, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.ColonTkn, p.ifNode(n.ReturnType, []byte(":")))
	p.printNode(n.ReturnType)
	p.printNode(n.Stmt)
}

func (p *Printer) StmtConstList(n *ast.StmtConstList) {
	p.printToken(n.ConstTkn, []byte("const"))
	p.printSeparatedList(n.Consts, n.SeparatorTkns, []byte(","))
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtConstant(n *ast.StmtConstant) {
	p.printNode(n.Name)
	p.printToken(n.EqualTkn, []byte("="))
	p.printNode(n.Expr)
}

func (p *Printer) StmtContinue(n *ast.StmtContinue) {
	p.printToken(n.ContinueTkn, []byte("continue"))
	p.printNode(n.Expr)
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtDeclare(n *ast.StmtDeclare) {
	p.printToken(n.DeclareTkn, []byte("declare"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printSeparatedList(n.Consts, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.ColonTkn, nil)
	if stmt, ok := n.Stmt.(*ast.StmtStmtList); ok && n.ColonTkn != nil {
		p.printToken(stmt.OpenCurlyBracketTkn, nil)
		p.printList(stmt.Stmts)
		p.printToken(stmt.CloseCurlyBracketTkn, nil)
	} else {
		p.printNode(n.Stmt)
	}
	p.printToken(n.EndDeclareTkn, p.ifToken(n.ColonTkn, []byte("enddeclare"), nil))
	p.printToken(n.SemiColonTkn, p.ifToken(n.ColonTkn, []byte(";"), nil))
}

func (p *Printer) StmtDefault(n *ast.StmtDefault) {
	p.printToken(n.DefaultTkn, []byte("default"))
	p.printToken(n.CaseSeparatorTkn, []byte(":"))
	p.printList(n.Stmts)
}

func (p *Printer) StmtDo(n *ast.StmtDo) {
	p.printToken(n.DoTkn, []byte("do"))
	p.printNode(n.Stmt)
	p.printToken(n.WhileTkn, []byte("while"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printNode(n.Cond)
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.SemiColonTkn, []byte(";"))

}

func (p *Printer) StmtEcho(n *ast.StmtEcho) {
	p.printToken(n.EchoTkn, []byte("echo"))
	p.printSeparatedList(n.Exprs, n.SeparatorTkns, []byte(","))
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtElse(n *ast.StmtElse) {
	p.printToken(n.ElseTkn, []byte("else"))
	p.printToken(n.ColonTkn, nil)
	if stmt, ok := n.Stmt.(*ast.StmtStmtList); ok && n.ColonTkn != nil {
		p.printToken(stmt.OpenCurlyBracketTkn, nil)
		p.printList(stmt.Stmts)
		p.printToken(stmt.CloseCurlyBracketTkn, nil)
	} else {
		p.printNode(n.Stmt)
	}
}

func (p *Printer) StmtElseIf(n *ast.StmtElseIf) {
	p.printToken(n.ElseIfTkn, []byte("elseif"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printNode(n.Cond)
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.ColonTkn, nil)
	if stmt, ok := n.Stmt.(*ast.StmtStmtList); ok && n.ColonTkn != nil {
		p.printToken(stmt.OpenCurlyBracketTkn, nil)
		p.printList(stmt.Stmts)
		p.printToken(stmt.CloseCurlyBracketTkn, nil)
	} else {
		p.printNode(n.Stmt)
	}
}

func (p *Printer) StmtExpression(n *ast.StmtExpression) {
	p.printNode(n.Expr)
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtFinally(n *ast.StmtFinally) {
	p.printToken(n.FinallyTkn, []byte("finally"))
	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	p.printList(n.Stmts)
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
}

func (p *Printer) StmtFor(n *ast.StmtFor) {
	p.printToken(n.ForTkn, []byte("for"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printSeparatedList(n.Init, n.InitSeparatorTkns, []byte(","))
	p.printToken(n.InitSemiColonTkn, []byte(";"))
	p.printSeparatedList(n.Cond, n.CondSeparatorTkns, []byte(","))
	p.printToken(n.CondSemiColonTkn, []byte(";"))
	p.printSeparatedList(n.Loop, n.LoopSeparatorTkns, []byte(","))
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.ColonTkn, nil)
	if stmt, ok := n.Stmt.(*ast.StmtStmtList); ok && n.ColonTkn != nil {
		p.printToken(stmt.OpenCurlyBracketTkn, nil)
		p.printList(stmt.Stmts)
		p.printToken(stmt.CloseCurlyBracketTkn, nil)
	} else {
		p.printNode(n.Stmt)
	}
	p.printToken(n.EndForTkn, p.ifToken(n.ColonTkn, []byte("endfor"), nil))
	p.printToken(n.SemiColonTkn, p.ifToken(n.ColonTkn, []byte(";"), nil))
}

func (p *Printer) StmtForeach(n *ast.StmtForeach) {
	p.printToken(n.ForeachTkn, []byte("foreach"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printNode(n.Expr)
	p.printToken(n.AsTkn, []byte("as"))
	p.printNode(n.Key)
	p.printToken(n.DoubleArrowTkn, p.ifNode(n.Key, []byte("=>")))
	p.printToken(n.AmpersandTkn, nil)
	p.printNode(n.Var)
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.ColonTkn, nil)
	if stmt, ok := n.Stmt.(*ast.StmtStmtList); ok && n.ColonTkn != nil {
		p.printToken(stmt.OpenCurlyBracketTkn, nil)
		p.printList(stmt.Stmts)
		p.printToken(stmt.CloseCurlyBracketTkn, nil)
	} else {
		p.printNode(n.Stmt)
	}
	p.printToken(n.EndForeachTkn, p.ifToken(n.ColonTkn, []byte("endforeach"), nil))
	p.printToken(n.SemiColonTkn, p.ifToken(n.ColonTkn, []byte(";"), nil))
}

func (p *Printer) StmtFunction(n *ast.StmtFunction) {
	p.printList(n.AttrGroups)
	p.printToken(n.FunctionTkn, []byte("function"))
	p.printToken(n.AmpersandTkn, nil)
	p.printNode(n.Name)
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printSeparatedList(n.Params, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.ColonTkn, p.ifNode(n.ReturnType, []byte(":")))
	p.printNode(n.ReturnType)
	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	p.printList(n.Stmts)
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
}

func (p *Printer) StmtGlobal(n *ast.StmtGlobal) {
	p.printToken(n.GlobalTkn, []byte("global"))
	p.printSeparatedList(n.Vars, n.SeparatorTkns, []byte(","))
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtGoto(n *ast.StmtGoto) {
	p.printToken(n.GotoTkn, []byte("goto"))
	p.printNode(n.Label)
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtHaltCompiler(n *ast.StmtHaltCompiler) {
	p.printToken(n.HaltCompilerTkn, []byte("__halt_compiler"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtIf(n *ast.StmtIf) {
	p.printToken(n.IfTkn, []byte("if"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printNode(n.Cond)
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.ColonTkn, nil)
	if stmt, ok := n.Stmt.(*ast.StmtStmtList); ok && n.ColonTkn != nil {
		p.printToken(stmt.OpenCurlyBracketTkn, nil)
		p.printList(stmt.Stmts)
		p.printToken(stmt.CloseCurlyBracketTkn, nil)
	} else {
		p.printNode(n.Stmt)
	}
	p.printList(n.ElseIf)
	p.printNode(n.Else)
	p.printToken(n.EndIfTkn, p.ifToken(n.ColonTkn, []byte("endif"), nil))
	p.printToken(n.SemiColonTkn, p.ifToken(n.ColonTkn, []byte(";"), nil))
}

func (p *Printer) StmtInlineHtml(n *ast.StmtInlineHtml) {
	p.state = PrinterStatePHP
	if p.last != nil && !bytes.HasSuffix(p.last, []byte("?>")) && !bytes.HasSuffix(p.last, []byte("?>\n")) {
		p.write([]byte("?>"))
	}

	p.printToken(n.InlineHtmlTkn, n.Value)
	p.state = PrinterStateHTML
}

func (p *Printer) StmtInterface(n *ast.StmtInterface) {
	p.printList(n.AttrGroups)
	p.printToken(n.InterfaceTkn, []byte("interface"))
	p.printNode(n.Name)
	p.printToken(n.ExtendsTkn, p.ifNodeList(n.Extends, []byte("extends")))
	p.printSeparatedList(n.Extends, n.ExtendsSeparatorTkns, []byte(","))
	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	p.printList(n.Stmts)
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
}

func (p *Printer) StmtLabel(n *ast.StmtLabel) {
	p.printNode(n.Name)
	p.printToken(n.ColonTkn, []byte(":"))
}

func (p *Printer) StmtNamespace(n *ast.StmtNamespace) {
	p.printToken(n.NsTkn, []byte("namespace"))
	p.printNode(n.Name)
	p.printToken(n.OpenCurlyBracketTkn, p.ifNodeList(n.Stmts, []byte("{")))
	p.printList(n.Stmts)
	p.printToken(n.CloseCurlyBracketTkn, p.ifNodeList(n.Stmts, []byte("}")))
	p.printToken(n.SemiColonTkn, p.ifNotNodeList(n.Stmts, []byte(";")))
}

func (p *Printer) StmtNop(n *ast.StmtNop) {
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtProperty(n *ast.StmtProperty) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, p.ifNode(n.Expr, []byte("=")))
	p.printNode(n.Expr)

	// It's for PHP 8.4 hooks
	//if len(n.Hooks) > 0 {
	//	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	//	p.printList(n.Hooks)
	//	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
	//}
}

func (p *Printer) StmtPropertyList(n *ast.StmtPropertyList) {
	p.printList(n.AttrGroups)
	p.printList(n.Modifiers)
	p.printNode(n.Type)
	p.printSeparatedList(n.Props, n.SeparatorTkns, []byte(","))

	/**
	 * It's for php 8.4
	 */
	//if len(n.Props) > 0 {
	//    if r, valid := n.Props[0].(*ast.StmtProperty); valid == true {
	//        if r.Hooks == nil || len(r.Hooks) == 0 {
	//            p.printToken(n.SemiColonTkn, []byte(";"))
	//        }
	//    } else {
	//        p.printToken(n.SemiColonTkn, []byte(";"))
	//    }
	//} else {
	p.printToken(n.SemiColonTkn, []byte(";"))
	//}

}

//func (p *Printer) StmtPropertyHook(n *ast.StmtPropertyHook) {
//	p.printList(n.Modifiers)
//	p.printToken(n.NameTkn, nil)
//	p.printToken(n.OpenParenthesisTkn, p.ifNodeList(n.Params, []byte("(")))
//	p.printSeparatedList(n.Params, n.SeparatorTkns, []byte(","))
//	p.printToken(n.CloseParenthesisTkn, p.ifNodeList(n.Params, []byte(")")))
//	p.printToken(n.OpenCurlyBracketTkn, nil)
//	p.printList(n.Stmts)
//	p.printToken(n.CloseCurlyBracketTkn, nil)
//	p.printToken(n.DoubleArrowTkn, nil)
//	p.printNode(n.Expr)
//	p.printToken(n.SemiColonTkn, nil)
//}

func (p *Printer) StmtReturn(n *ast.StmtReturn) {
	p.printToken(n.ReturnTkn, []byte("return"))
	p.printNode(n.Expr)
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtStatic(n *ast.StmtStatic) {
	p.printToken(n.StaticTkn, []byte("static"))
	p.printSeparatedList(n.Vars, n.SeparatorTkns, []byte(","))
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtStaticVar(n *ast.StmtStaticVar) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, p.ifNode(n.Expr, []byte("=")))
	p.printNode(n.Expr)
}

func (p *Printer) StmtStmtList(n *ast.StmtStmtList) {
	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	p.printList(n.Stmts)
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
}

func (p *Printer) StmtSwitch(n *ast.StmtSwitch) {
	p.printToken(n.SwitchTkn, []byte("switch"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printNode(n.Cond)
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.ColonTkn, nil)
	p.printToken(n.OpenCurlyBracketTkn, p.ifNotToken(n.ColonTkn, []byte("{")))
	p.printToken(n.CaseSeparatorTkn, nil)
	p.printList(n.Cases)
	p.printToken(n.CloseCurlyBracketTkn, p.ifNotToken(n.ColonTkn, []byte("}")))
	p.printToken(n.EndSwitchTkn, p.ifToken(n.ColonTkn, []byte("endswitch"), nil))
	p.printToken(n.SemiColonTkn, p.ifToken(n.ColonTkn, []byte(";"), nil))
}

func (p *Printer) StmtThrow(n *ast.StmtThrow) {
	p.printToken(n.ThrowTkn, []byte("throw"))
	p.printNode(n.Expr)
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtTrait(n *ast.StmtTrait) {
	p.printList(n.AttrGroups)
	p.printToken(n.TraitTkn, []byte("trait"))
	p.printNode(n.Name)
	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	p.printList(n.Stmts)
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
}

func (p *Printer) StmtTraitUse(n *ast.StmtTraitUse) {
	p.printToken(n.UseTkn, []byte("use"))
	p.printSeparatedList(n.Traits, n.SeparatorTkns, []byte(","))
	p.printToken(n.OpenCurlyBracketTkn, p.ifNodeList(n.Adaptations, []byte("{")))
	p.printList(n.Adaptations)
	p.printToken(n.CloseCurlyBracketTkn, p.ifNodeList(n.Adaptations, []byte("}")))
	p.printToken(n.SemiColonTkn, p.ifNotToken(n.OpenCurlyBracketTkn, p.ifNotNodeList(n.Adaptations, []byte(";"))))
}

func (p *Printer) StmtTraitUseAlias(n *ast.StmtTraitUseAlias) {
	p.printNode(n.Trait)
	p.printToken(n.DoubleColonTkn, p.ifNode(n.Trait, []byte("::")))
	p.printNode(n.Method)
	p.printToken(n.AsTkn, []byte("as"))
	p.printNode(n.Modifier)
	p.printNode(n.Alias)
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtTraitUsePrecedence(n *ast.StmtTraitUsePrecedence) {
	p.printNode(n.Trait)
	p.printToken(n.DoubleColonTkn, p.ifNode(n.Trait, []byte("::")))
	p.printNode(n.Method)
	p.printToken(n.InsteadofTkn, []byte("insteadof"))
	p.printSeparatedList(n.Insteadof, n.SeparatorTkns, []byte(","))
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtTry(n *ast.StmtTry) {
	p.printToken(n.TryTkn, []byte("try"))
	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	p.printList(n.Stmts)
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
	p.printList(n.Catches)
	p.printNode(n.Finally)
}

func (p *Printer) StmtUnset(n *ast.StmtUnset) {
	p.printToken(n.UnsetTkn, []byte("unset"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printSeparatedList(n.Vars, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtUse(n *ast.StmtUseList) {
	p.printToken(n.UseTkn, []byte("use"))
	p.printNode(n.Type)
	p.printSeparatedList(n.Uses, n.SeparatorTkns, []byte(","))
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtGroupUse(n *ast.StmtGroupUseList) {
	p.printToken(n.UseTkn, []byte("use"))
	p.printNode(n.Type)
	p.printToken(n.LeadingNsSeparatorTkn, nil)
	p.printNode(n.Prefix)
	p.printToken(n.NsSeparatorTkn, []byte("\\"))
	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	p.printSeparatedList(n.Uses, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
	p.printToken(n.SemiColonTkn, []byte(";"))
}

func (p *Printer) StmtUseDeclaration(n *ast.StmtUse) {
	p.printNode(n.Type)
	p.printToken(n.NsSeparatorTkn, nil)
	p.printNode(n.Use)
	p.printToken(n.AsTkn, p.ifNode(n.Alias, []byte("as")))
	p.printNode(n.Alias)
}

func (p *Printer) StmtWhile(n *ast.StmtWhile) {
	p.printToken(n.WhileTkn, []byte("while"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printNode(n.Cond)
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.ColonTkn, nil)
	if stmt, ok := n.Stmt.(*ast.StmtStmtList); ok && n.ColonTkn != nil {
		p.printToken(stmt.OpenCurlyBracketTkn, nil)
		p.printList(stmt.Stmts)
		p.printToken(stmt.CloseCurlyBracketTkn, nil)
	} else {
		p.printNode(n.Stmt)
	}
	p.printToken(n.EndWhileTkn, p.ifToken(n.ColonTkn, []byte("endwhile"), nil))
	p.printToken(n.SemiColonTkn, p.ifToken(n.ColonTkn, []byte(";"), nil))
}

func (p *Printer) ExprArray(n *ast.ExprArray) {
	p.printToken(n.ArrayTkn, nil)
	p.printToken(n.OpenBracketTkn, p.ifToken(n.ArrayTkn, []byte("("), []byte("[")))
	p.printSeparatedList(n.Items, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseBracketTkn, p.ifToken(n.ArrayTkn, []byte(")"), []byte("]")))
}

func (p *Printer) ExprArrayDimFetch(n *ast.ExprArrayDimFetch) {
	p.printNode(n.Var)
	p.printToken(n.OpenBracketTkn, []byte("["))
	p.printNode(n.Dim)
	p.printToken(n.CloseBracketTkn, []byte("]"))
}

func (p *Printer) ExprArrayItem(n *ast.ExprArrayItem) {
	p.printToken(n.EllipsisTkn, nil)
	p.printNode(n.Key)
	p.printToken(n.DoubleArrowTkn, p.ifNode(n.Key, []byte("=>")))
	p.printToken(n.AmpersandTkn, nil)
	p.printNode(n.Val)
}

func (p *Printer) ExprArrowFunction(n *ast.ExprArrowFunction) {
	p.printList(n.AttrGroups)
	p.printToken(n.StaticTkn, nil)
	p.printToken(n.FnTkn, []byte("fn"))
	p.printToken(n.AmpersandTkn, nil)
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printSeparatedList(n.Params, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.ColonTkn, p.ifNode(n.ReturnType, []byte(":")))
	p.printNode(n.ReturnType)
	p.printToken(n.DoubleArrowTkn, []byte("=>"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprBitwiseNot(n *ast.ExprBitwiseNot) {
	p.printToken(n.TildaTkn, []byte("~"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprBooleanNot(n *ast.ExprBooleanNot) {
	p.printToken(n.ExclamationTkn, []byte("!"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprBrackets(n *ast.ExprBrackets) {
	p.printToken(n.OpenParenthesisTkn, nil)
	p.printNode(n.Expr)
	p.printToken(n.CloseParenthesisTkn, nil)
}

func (p *Printer) ExprClassConstFetch(n *ast.ExprClassConstFetch) {
	p.printNode(n.Class)
	p.printToken(n.DoubleColonTkn, []byte("::"))
	p.printNode(n.Const)
}

func (p *Printer) ExprClone(n *ast.ExprClone) {
	p.printToken(n.CloneTkn, []byte("clone"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprClosure(n *ast.ExprClosure) {
	p.printList(n.AttrGroups)
	p.printToken(n.StaticTkn, nil)
	p.printToken(n.FunctionTkn, []byte("function"))
	p.printToken(n.AmpersandTkn, nil)
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printSeparatedList(n.Params, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.UseTkn, p.ifNodeList(n.Uses, []byte("use")))
	p.printToken(n.UseOpenParenthesisTkn, p.ifNodeList(n.Uses, []byte("(")))
	p.printSeparatedList(n.Uses, n.UseSeparatorTkns, []byte(","))
	p.printToken(n.UseCloseParenthesisTkn, p.ifNodeList(n.Uses, []byte(")")))
	p.printToken(n.ColonTkn, p.ifNode(n.ReturnType, []byte(":")))
	p.printNode(n.ReturnType)
	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	p.printList(n.Stmts)
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
}

func (p *Printer) ExprClosureUse(n *ast.ExprClosureUse) {
	p.printToken(n.AmpersandTkn, nil)
	p.printNode(n.Var)
}

func (p *Printer) ExprConstFetch(n *ast.ExprConstFetch) {
	p.printNode(n.Const)
}

func (p *Printer) ExprEmpty(n *ast.ExprEmpty) {
	p.printToken(n.EmptyTkn, []byte("empty"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printNode(n.Expr)
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
}

func (p *Printer) ExprErrorSuppress(n *ast.ExprErrorSuppress) {
	p.printToken(n.AtTkn, []byte("@"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprEval(n *ast.ExprEval) {
	p.printToken(n.EvalTkn, []byte("eval"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printNode(n.Expr)
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
}

func (p *Printer) ExprExit(n *ast.ExprExit) {
	p.printToken(n.ExitTkn, []byte("exit"))
	p.printToken(n.OpenParenthesisTkn, nil)
	p.printNode(n.Expr)
	p.printToken(n.CloseParenthesisTkn, p.ifToken(n.OpenParenthesisTkn, []byte(")"), nil))
}

func (p *Printer) ExprFunctionCall(n *ast.ExprFunctionCall) {
	p.printNode(n.Function)
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printSeparatedList(n.Args, n.SeparatorTkns, []byte(","))
	p.printToken(n.EllipsisTkn, nil)
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
}

func (p *Printer) ExprInclude(n *ast.ExprInclude) {
	p.printToken(n.IncludeTkn, []byte("include"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprIncludeOnce(n *ast.ExprIncludeOnce) {
	p.printToken(n.IncludeOnceTkn, []byte("include_once"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprInstanceOf(n *ast.ExprInstanceOf) {
	p.printNode(n.Expr)
	p.printToken(n.InstanceOfTkn, []byte("instanceof"))
	p.printNode(n.Class)
}

func (p *Printer) ExprIsset(n *ast.ExprIsset) {
	p.printToken(n.IssetTkn, []byte("isset"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printSeparatedList(n.Vars, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
}

func (p *Printer) ExprList(n *ast.ExprList) {
	p.printToken(n.ListTkn, p.ifToken(n.OpenBracketTkn, nil, []byte("list")))
	p.printToken(n.OpenBracketTkn, []byte("("))
	p.printSeparatedList(n.Items, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseBracketTkn, []byte(")"))
}

func (p *Printer) ExprMethodCall(n *ast.ExprMethodCall) {
	p.printNode(n.Var)
	p.printToken(n.ObjectOperatorTkn, []byte("->"))
	p.printToken(n.OpenCurlyBracketTkn, nil)
	p.printNode(n.Method)
	p.printToken(n.CloseCurlyBracketTkn, nil)
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printSeparatedList(n.Args, n.SeparatorTkns, []byte(","))
	p.printToken(n.EllipsisTkn, nil)
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
}

func (p *Printer) ExprNullsafeMethodCall(n *ast.ExprNullsafeMethodCall) {
	p.printNode(n.Var)
	p.printToken(n.ObjectOperatorTkn, []byte("?->"))
	p.printToken(n.OpenCurlyBracketTkn, nil)
	p.printNode(n.Method)
	p.printToken(n.CloseCurlyBracketTkn, nil)
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printSeparatedList(n.Args, n.SeparatorTkns, []byte(","))
	p.printToken(n.EllipsisTkn, nil)
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
}

func (p *Printer) ExprNew(n *ast.ExprNew) {
	p.printToken(n.NewTkn, []byte("new"))
	p.printNode(n.Class)
	p.printToken(n.OpenParenthesisTkn, p.ifNodeList(n.Args, []byte("(")))
	p.printSeparatedList(n.Args, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseParenthesisTkn, p.ifNodeList(n.Args, []byte(")")))
}

func (p *Printer) ExprPostDec(n *ast.ExprPostDec) {
	p.printNode(n.Var)
	p.printToken(n.DecTkn, []byte("--"))
}

func (p *Printer) ExprPostInc(n *ast.ExprPostInc) {
	p.printNode(n.Var)
	p.printToken(n.IncTkn, []byte("++"))
}

func (p *Printer) ExprPreDec(n *ast.ExprPreDec) {
	p.printToken(n.DecTkn, []byte("--"))
	p.printNode(n.Var)
}

func (p *Printer) ExprPreInc(n *ast.ExprPreInc) {
	p.printToken(n.IncTkn, []byte("++"))
	p.printNode(n.Var)
}

func (p *Printer) ExprPrint(n *ast.ExprPrint) {
	p.printToken(n.PrintTkn, []byte("print"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprPropertyFetch(n *ast.ExprPropertyFetch) {
	p.printNode(n.Var)
	p.printToken(n.ObjectOperatorTkn, []byte("->"))
	p.printToken(n.OpenCurlyBracketTkn, nil)
	p.printNode(n.Prop)
	p.printToken(n.CloseCurlyBracketTkn, nil)
}

func (p *Printer) ExprNullsafePropertyFetch(n *ast.ExprNullsafePropertyFetch) {
	p.printNode(n.Var)
	p.printToken(n.ObjectOperatorTkn, []byte("?->"))
	p.printToken(n.OpenCurlyBracketTkn, nil)
	p.printNode(n.Prop)
	p.printToken(n.CloseCurlyBracketTkn, nil)
}

func (p *Printer) ExprRequire(n *ast.ExprRequire) {
	p.printToken(n.RequireTkn, []byte("require"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprRequireOnce(n *ast.ExprRequireOnce) {
	p.printToken(n.RequireOnceTkn, []byte("require_once"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprShellExec(n *ast.ExprShellExec) {
	p.printToken(n.OpenBacktickTkn, []byte("`"))
	p.printList(n.Parts)
	p.printToken(n.CloseBacktickTkn, []byte("`"))
}

func (p *Printer) ExprStaticCall(n *ast.ExprStaticCall) {
	p.printNode(n.Class)
	p.printToken(n.DoubleColonTkn, []byte("::"))
	p.printToken(n.OpenCurlyBracketTkn, nil)
	p.printNode(n.Call)
	p.printToken(n.CloseCurlyBracketTkn, nil)
	p.printToken(n.OpenParenthesisTkn, p.ifNodeList(n.Args, []byte("(")))
	p.printSeparatedList(n.Args, n.SeparatorTkns, []byte(","))
	p.printToken(n.EllipsisTkn, nil)
	p.printToken(n.CloseParenthesisTkn, p.ifNodeList(n.Args, []byte(")")))
}

func (p *Printer) ExprStaticPropertyFetch(n *ast.ExprStaticPropertyFetch) {
	p.printNode(n.Class)
	p.printToken(n.DoubleColonTkn, []byte("::"))
	p.printNode(n.Prop)
}

func (p *Printer) ExprTernary(n *ast.ExprTernary) {
	p.printNode(n.Cond)
	p.printToken(n.QuestionTkn, []byte("?"))
	p.printNode(n.IfTrue)
	p.printToken(n.ColonTkn, []byte(":"))
	p.printNode(n.IfFalse)
}

func (p *Printer) ExprUnaryMinus(n *ast.ExprUnaryMinus) {
	p.printToken(n.MinusTkn, []byte("-"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprUnaryPlus(n *ast.ExprUnaryPlus) {
	p.printToken(n.PlusTkn, []byte("+"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprVariable(n *ast.ExprVariable) {
	p.printToken(n.DollarTkn, nil)
	p.printToken(n.OpenCurlyBracketTkn, nil)
	p.printNode(n.Name)
	p.printToken(n.CloseCurlyBracketTkn, nil)
}

func (p *Printer) ExprYield(n *ast.ExprYield) {
	p.printToken(n.YieldTkn, []byte("yield"))
	p.printNode(n.Key)
	p.printToken(n.DoubleArrowTkn, p.ifNode(n.Key, []byte("=>")))
	p.printNode(n.Val)
}

func (p *Printer) ExprYieldFrom(n *ast.ExprYieldFrom) {
	p.printToken(n.YieldFromTkn, []byte("yield from"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssign(n *ast.ExprAssign) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte("="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignReference(n *ast.ExprAssignReference) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte("="))
	p.printToken(n.AmpersandTkn, []byte("&"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignBitwiseAnd(n *ast.ExprAssignBitwiseAnd) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte("&="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignBitwiseOr(n *ast.ExprAssignBitwiseOr) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte("|="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignBitwiseXor(n *ast.ExprAssignBitwiseXor) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte("^="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignCoalesce(n *ast.ExprAssignCoalesce) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte("??="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignConcat(n *ast.ExprAssignConcat) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte(".="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignDiv(n *ast.ExprAssignDiv) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte("/="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignMinus(n *ast.ExprAssignMinus) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte("-="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignMod(n *ast.ExprAssignMod) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte("%="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignMul(n *ast.ExprAssignMul) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte("*="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignPlus(n *ast.ExprAssignPlus) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte("+="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignPow(n *ast.ExprAssignPow) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte("**="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignShiftLeft(n *ast.ExprAssignShiftLeft) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte("<<="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprAssignShiftRight(n *ast.ExprAssignShiftRight) {
	p.printNode(n.Var)
	p.printToken(n.EqualTkn, []byte(">>="))
	p.printNode(n.Expr)
}

func (p *Printer) ExprBinaryBitwiseAnd(n *ast.ExprBinaryBitwiseAnd) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("&"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryBitwiseOr(n *ast.ExprBinaryBitwiseOr) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("|"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryBitwiseXor(n *ast.ExprBinaryBitwiseXor) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("^"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryBooleanAnd(n *ast.ExprBinaryBooleanAnd) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("&&"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryBooleanOr(n *ast.ExprBinaryBooleanOr) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("||"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryCoalesce(n *ast.ExprBinaryCoalesce) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("??"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryConcat(n *ast.ExprBinaryConcat) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("."))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryDiv(n *ast.ExprBinaryDiv) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("/"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryEqual(n *ast.ExprBinaryEqual) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("=="))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryGreater(n *ast.ExprBinaryGreater) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte(">"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryGreaterOrEqual(n *ast.ExprBinaryGreaterOrEqual) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte(">="))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryIdentical(n *ast.ExprBinaryIdentical) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("==="))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryLogicalAnd(n *ast.ExprBinaryLogicalAnd) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("and"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryLogicalOr(n *ast.ExprBinaryLogicalOr) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("or"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryLogicalXor(n *ast.ExprBinaryLogicalXor) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("xor"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryMinus(n *ast.ExprBinaryMinus) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("-"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryMod(n *ast.ExprBinaryMod) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("%"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryMul(n *ast.ExprBinaryMul) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("*"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryNotEqual(n *ast.ExprBinaryNotEqual) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("!="))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryNotIdentical(n *ast.ExprBinaryNotIdentical) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("!=="))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryPlus(n *ast.ExprBinaryPlus) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("+"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryPow(n *ast.ExprBinaryPow) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("**"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryShiftLeft(n *ast.ExprBinaryShiftLeft) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("<<"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinaryShiftRight(n *ast.ExprBinaryShiftRight) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte(">>"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinarySmaller(n *ast.ExprBinarySmaller) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("<"))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinarySmallerOrEqual(n *ast.ExprBinarySmallerOrEqual) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("<="))
	p.printNode(n.Right)
}

func (p *Printer) ExprBinarySpaceship(n *ast.ExprBinarySpaceship) {
	p.printNode(n.Left)
	p.printToken(n.OpTkn, []byte("<=>"))
	p.printNode(n.Right)
}

func (p *Printer) ExprCastArray(n *ast.ExprCastArray) {
	p.printToken(n.CastTkn, []byte("(array)"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprCastBool(n *ast.ExprCastBool) {
	p.printToken(n.CastTkn, []byte("(bool)"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprCastDouble(n *ast.ExprCastDouble) {
	p.printToken(n.CastTkn, []byte("(float)"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprCastInt(n *ast.ExprCastInt) {
	p.printToken(n.CastTkn, []byte("(int)"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprCastObject(n *ast.ExprCastObject) {
	p.printToken(n.CastTkn, []byte("(object)"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprCastString(n *ast.ExprCastString) {
	p.printToken(n.CastTkn, []byte("(string)"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprCastUnset(n *ast.ExprCastUnset) {
	p.printToken(n.CastTkn, []byte("(unset)"))
	p.printNode(n.Expr)
}

func (p *Printer) ExprMatch(n *ast.ExprMatch) {
	p.printToken(n.MatchTkn, []byte("match"))
	p.printToken(n.OpenParenthesisTkn, []byte("("))
	p.printNode(n.Expr)
	p.printToken(n.CloseParenthesisTkn, []byte(")"))
	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	p.printSeparatedList(n.Arms, n.SeparatorTkns, []byte(","))
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
}

func (p *Printer) ExprThrow(n *ast.ExprThrow) {
	p.printToken(n.ThrowTkn, []byte("throw"))
	p.printNode(n.Expr)
}

func (p *Printer) ScalarDnumber(n *ast.ScalarDnumber) {
	p.printToken(n.NumberTkn, n.Value)
}

func (p *Printer) ScalarEncapsed(n *ast.ScalarEncapsed) {
	p.printToken(n.OpenQuoteTkn, []byte("\""))
	p.printList(n.Parts)
	p.printToken(n.CloseQuoteTkn, []byte("\""))
}

func (p *Printer) ScalarEncapsedStringPart(n *ast.ScalarEncapsedStringPart) {
	p.printToken(n.EncapsedStrTkn, n.Value)
}

func (p *Printer) ScalarEncapsedStringVar(n *ast.ScalarEncapsedStringVar) {
	p.printToken(n.DollarOpenCurlyBracketTkn, []byte("${"))
	p.printNode(n.Name)
	p.printToken(n.OpenSquareBracketTkn, p.ifNode(n.Dim, []byte("[")))
	p.printNode(n.Dim)
	p.printToken(n.CloseSquareBracketTkn, p.ifNode(n.Dim, []byte("]")))
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
}

func (p *Printer) ScalarEncapsedStringBrackets(n *ast.ScalarEncapsedStringBrackets) {
	p.printToken(n.OpenCurlyBracketTkn, []byte("{"))
	p.printNode(n.Var)
	p.printToken(n.CloseCurlyBracketTkn, []byte("}"))
}

func (p *Printer) ScalarHeredoc(n *ast.ScalarHeredoc) {
	p.printToken(n.OpenHeredocTkn, []byte("<<<EOT\n"))
	p.printList(n.Parts)
	p.printToken(n.CloseHeredocTkn, []byte("EOT"))
}

func (p *Printer) ScalarLnumber(n *ast.ScalarLnumber) {
	p.printToken(n.NumberTkn, n.Value)
}

func (p *Printer) ScalarMagicConstant(n *ast.ScalarMagicConstant) {
	p.printToken(n.MagicConstTkn, n.Value)
}

func (p *Printer) ScalarString(n *ast.ScalarString) {
	p.printToken(n.MinusTkn, nil)
	p.printToken(n.StringTkn, n.Value)
}

func (p *Printer) NameName(n *ast.Name) {
	p.printSeparatedList(n.Parts, n.SeparatorTkns, []byte("\\"))
}

func (p *Printer) NameFullyQualified(n *ast.NameFullyQualified) {
	p.printToken(n.NsSeparatorTkn, []byte("\\"))
	p.printSeparatedList(n.Parts, n.SeparatorTkns, []byte("\\"))
}

func (p *Printer) NameRelative(n *ast.NameRelative) {
	p.printToken(n.NsTkn, []byte("namespace"))
	p.printToken(n.NsSeparatorTkn, []byte("\\"))
	p.printSeparatedList(n.Parts, n.SeparatorTkns, []byte("\\"))
}

func (p *Printer) NameNamePart(n *ast.NamePart) {
	p.printToken(n.StringTkn, n.Value)
}
