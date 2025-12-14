package interpreter

import (
	"fmt"
	"go/ast"
	"go/token"
	"reflect"

	"github.com/llyb120/goscript2/runtime"
)

// execBlockStmt 执行块语句
func (i *Interpreter) execBlockStmt(stmt *ast.BlockStmt) ([]runtime.Value, error) {
	if stmt == nil {
		return nil, nil
	}

	// 创建新作用域
	blockScope := runtime.NewScope(i.scope)
	oldScope := i.scope
	i.scope = blockScope
	defer func() {
		i.scope = oldScope
	}()

	// 执行语句列表
	for _, s := range stmt.List {
		if err := i.execStmt(s); err != nil {
			return nil, err
		}
	}

	return nil, nil
}

// execStmt 执行语句
func (i *Interpreter) execStmt(stmt ast.Stmt) error {
	switch s := stmt.(type) {
	case *ast.ExprStmt:
		_, err := i.evalExpr(s.X)
		return err

	case *ast.AssignStmt:
		return i.execAssignStmt(s)

	case *ast.DeclStmt:
		return i.execGenDecl(s.Decl.(*ast.GenDecl))

	case *ast.IfStmt:
		return i.execIfStmt(s)

	case *ast.ForStmt:
		return i.execForStmt(s)

	case *ast.RangeStmt:
		return i.execRangeStmt(s)

	case *ast.ReturnStmt:
		return i.execReturnStmt(s)

	case *ast.BlockStmt:
		_, err := i.execBlockStmt(s)
		return err

	case *ast.IncDecStmt:
		return i.execIncDecStmt(s)

	case *ast.SwitchStmt:
		return i.execSwitchStmt(s)

	case *ast.TypeSwitchStmt:
		return i.execTypeSwitchStmt(s)

	case *ast.SelectStmt:
		return i.execSelectStmt(s)

	case *ast.GoStmt:
		return i.execGoStmt(s)

	case *ast.DeferStmt:
		return i.execDeferStmt(s)

	case *ast.SendStmt:
		return i.execSendStmt(s)

	case *ast.BranchStmt:
		return i.execBranchStmt(s)

	case *ast.LabeledStmt:
		return i.execStmt(s.Stmt)

	case *ast.EmptyStmt:
		return nil

	default:
		return fmt.Errorf("unsupported statement type: %T", stmt)
	}
}

// execAssignStmt 执行赋值语句
func (i *Interpreter) execAssignStmt(stmt *ast.AssignStmt) error {
	// 求值右边的表达式
	var values []runtime.Value
	for _, rhs := range stmt.Rhs {
		val, err := i.evalExpr(rhs)
		if err != nil {
			return err
		}

		// 检查是否是多返回值
		if mv, ok := val.Value.Interface().(*MultiValue); ok {
			// 展开多返回值
			for _, v := range mv.Values {
				values = append(values, runtime.Value{
					Type:  v.Type(),
					Value: v,
				})
			}
		} else {
			values = append(values, val)
		}
	}

	// 赋值给左边
	for idx, lhs := range stmt.Lhs {
		if idx >= len(values) {
			return fmt.Errorf("not enough values to assign")
		}

		val := values[idx]

		switch stmt.Tok {
		case token.DEFINE: // :=
			// 定义新变量
			if ident, ok := lhs.(*ast.Ident); ok {
				i.scope.Set(ident.Name, val)
			} else {
				return fmt.Errorf("cannot define non-identifier")
			}

		case token.ASSIGN: // =
			// 赋值
			if err := i.assignToExpr(lhs, val); err != nil {
				return err
			}

		case token.ADD_ASSIGN: // +=
			old, err := i.evalExpr(lhs)
			if err != nil {
				return err
			}
			newVal, err := i.evalBinaryOp(old, val, token.ADD)
			if err != nil {
				return err
			}
			if err := i.assignToExpr(lhs, newVal); err != nil {
				return err
			}

		case token.SUB_ASSIGN: // -=
			old, err := i.evalExpr(lhs)
			if err != nil {
				return err
			}
			newVal, err := i.evalBinaryOp(old, val, token.SUB)
			if err != nil {
				return err
			}
			if err := i.assignToExpr(lhs, newVal); err != nil {
				return err
			}

		case token.MUL_ASSIGN: // *=
			old, err := i.evalExpr(lhs)
			if err != nil {
				return err
			}
			newVal, err := i.evalBinaryOp(old, val, token.MUL)
			if err != nil {
				return err
			}
			if err := i.assignToExpr(lhs, newVal); err != nil {
				return err
			}

		case token.QUO_ASSIGN: // /=
			old, err := i.evalExpr(lhs)
			if err != nil {
				return err
			}
			newVal, err := i.evalBinaryOp(old, val, token.QUO)
			if err != nil {
				return err
			}
			if err := i.assignToExpr(lhs, newVal); err != nil {
				return err
			}

		case token.REM_ASSIGN: // %=
			old, err := i.evalExpr(lhs)
			if err != nil {
				return err
			}
			newVal, err := i.evalBinaryOp(old, val, token.REM)
			if err != nil {
				return err
			}
			if err := i.assignToExpr(lhs, newVal); err != nil {
				return err
			}
		}
	}

	return nil
}

// assignToExpr 赋值到表达式
func (i *Interpreter) assignToExpr(expr ast.Expr, val runtime.Value) error {
	switch e := expr.(type) {
	case *ast.Ident:
		// 赋值到变量
		return i.scope.Update(e.Name, val)

	case *ast.IndexExpr:
		// 赋值到索引
		container, err := i.evalExpr(e.X)
		if err != nil {
			return err
		}
		index, err := i.evalExpr(e.Index)
		if err != nil {
			return err
		}

		switch container.Value.Kind() {
		case reflect.Array, reflect.Slice: // 数组或切片
			idx := int(index.Value.Int())
			container.Value.Index(idx).Set(val.Value)
		case reflect.Map:
			container.Value.SetMapIndex(index.Value, val.Value)
		}
		return nil

	case *ast.SelectorExpr:
		// 赋值到字段
		obj, err := i.evalExpr(e.X)
		if err != nil {
			return err
		}

		objVal := obj.Value
		if objVal.Kind() == reflect.Ptr {
			objVal = objVal.Elem()
		}

		if objVal.Kind() == reflect.Struct {
			field := objVal.FieldByName(e.Sel.Name)
			if field.IsValid() && field.CanSet() {
				field.Set(val.Value)
				return nil
			}
		}
		return fmt.Errorf("cannot assign to %s", e.Sel.Name)

	case *ast.StarExpr:
		// 赋值到指针
		ptr, err := i.evalExpr(e.X)
		if err != nil {
			return err
		}
		if ptr.Value.Kind() != reflect.Ptr {
			return fmt.Errorf("cannot dereference non-pointer")
		}
		ptr.Value.Elem().Set(val.Value)
		return nil
	}

	return fmt.Errorf("cannot assign to expression")
}

// execIfStmt 执行 if 语句
func (i *Interpreter) execIfStmt(stmt *ast.IfStmt) error {
	// 执行初始化语句
	if stmt.Init != nil {
		if err := i.execStmt(stmt.Init); err != nil {
			return err
		}
	}

	// 求值条件
	cond, err := i.evalExpr(stmt.Cond)
	if err != nil {
		return err
	}

	if cond.Value.Bool() {
		// 执行 then 分支
		_, err := i.execBlockStmt(stmt.Body)
		return err
	} else if stmt.Else != nil {
		// 执行 else 分支
		return i.execStmt(stmt.Else)
	}

	return nil
}

// execForStmt 执行 for 语句
func (i *Interpreter) execForStmt(stmt *ast.ForStmt) error {
	// 创建新作用域
	forScope := runtime.NewScope(i.scope)
	oldScope := i.scope
	i.scope = forScope
	defer func() {
		i.scope = oldScope
	}()

	// 执行初始化语句
	if stmt.Init != nil {
		if err := i.execStmt(stmt.Init); err != nil {
			return err
		}
	}

	// 循环
	for {
		// 检查条件
		if stmt.Cond != nil {
			cond, err := i.evalExpr(stmt.Cond)
			if err != nil {
				return err
			}
			if !cond.Value.Bool() {
				break
			}
		}

		// 执行循环体
		if _, err := i.execBlockStmt(stmt.Body); err != nil {
			if _, ok := err.(*BreakError); ok {
				break
			}
			if _, ok := err.(*ContinueError); ok {
				// 继续下一次循环
			} else {
				return err
			}
		}

		// 执行后置语句
		if stmt.Post != nil {
			if err := i.execStmt(stmt.Post); err != nil {
				return err
			}
		}
	}

	return nil
}

// execRangeStmt 执行 range 语句
func (i *Interpreter) execRangeStmt(stmt *ast.RangeStmt) error {
	// 求值 range 表达式
	rangeVal, err := i.evalExpr(stmt.X)
	if err != nil {
		return err
	}

	// 创建新作用域
	rangeScope := runtime.NewScope(i.scope)
	oldScope := i.scope
	i.scope = rangeScope
	defer func() {
		i.scope = oldScope
	}()

	// 根据类型进行 range
	switch rangeVal.Value.Kind() {
	case reflect.Array, reflect.Slice:
		// 数组或切片
		for idx := 0; idx < rangeVal.Value.Len(); idx++ {
			// 设置索引变量
			if stmt.Key != nil {
				if ident, ok := stmt.Key.(*ast.Ident); ok && ident.Name != "_" {
					i.scope.Set(ident.Name, runtime.Value{
						Type:  reflect.TypeOf(idx),
						Value: reflect.ValueOf(idx),
					})
				}
			}

			// 设置值变量
			if stmt.Value != nil {
				if ident, ok := stmt.Value.(*ast.Ident); ok && ident.Name != "_" {
					elem := rangeVal.Value.Index(idx)
					i.scope.Set(ident.Name, runtime.Value{
						Type:  elem.Type(),
						Value: elem,
					})
				}
			}

			// 执行循环体
			if _, err := i.execBlockStmt(stmt.Body); err != nil {
				if _, ok := err.(*BreakError); ok {
					break
				}
				if _, ok := err.(*ContinueError); ok {
					continue
				}
				return err
			}
		}

	case reflect.Map:
		// Map
		iter := rangeVal.Value.MapRange()
		for iter.Next() {
			// 设置 key
			if stmt.Key != nil {
				if ident, ok := stmt.Key.(*ast.Ident); ok && ident.Name != "_" {
					i.scope.Set(ident.Name, runtime.Value{
						Type:  iter.Key().Type(),
						Value: iter.Key(),
					})
				}
			}

			// 设置 value
			if stmt.Value != nil {
				if ident, ok := stmt.Value.(*ast.Ident); ok && ident.Name != "_" {
					i.scope.Set(ident.Name, runtime.Value{
						Type:  iter.Value().Type(),
						Value: iter.Value(),
					})
				}
			}

			// 执行循环体
			if _, err := i.execBlockStmt(stmt.Body); err != nil {
				if _, ok := err.(*BreakError); ok {
					break
				}
				if _, ok := err.(*ContinueError); ok {
					continue
				}
				return err
			}
		}

	case reflect.Chan:
		// Channel
		for {
			val, ok := rangeVal.Value.Recv()
			if !ok {
				break
			}

			// 设置值变量
			if stmt.Key != nil {
				if ident, ok := stmt.Key.(*ast.Ident); ok && ident.Name != "_" {
					i.scope.Set(ident.Name, runtime.Value{
						Type:  val.Type(),
						Value: val,
					})
				}
			}

			// 执行循环体
			if _, err := i.execBlockStmt(stmt.Body); err != nil {
				if _, ok := err.(*BreakError); ok {
					break
				}
				if _, ok := err.(*ContinueError); ok {
					continue
				}
				return err
			}
		}
	}

	return nil
}

// execReturnStmt 执行 return 语句
func (i *Interpreter) execReturnStmt(stmt *ast.ReturnStmt) error {
	var results []runtime.Value

	for _, expr := range stmt.Results {
		val, err := i.evalExpr(expr)
		if err != nil {
			return err
		}
		results = append(results, val)
	}

	return &ReturnError{Values: results}
}

// execIncDecStmt 执行 ++ 或 -- 语句
func (i *Interpreter) execIncDecStmt(stmt *ast.IncDecStmt) error {
	val, err := i.evalExpr(stmt.X)
	if err != nil {
		return err
	}

	one := runtime.Value{
		Type:  val.Type,
		Value: reflect.ValueOf(1).Convert(val.Type),
	}

	var newVal runtime.Value
	if stmt.Tok == token.INC {
		newVal, err = i.evalBinaryOp(val, one, token.ADD)
	} else {
		newVal, err = i.evalBinaryOp(val, one, token.SUB)
	}

	if err != nil {
		return err
	}

	return i.assignToExpr(stmt.X, newVal)
}

// execSwitchStmt 执行 switch 语句
func (i *Interpreter) execSwitchStmt(stmt *ast.SwitchStmt) error {
	// 执行初始化语句
	if stmt.Init != nil {
		if err := i.execStmt(stmt.Init); err != nil {
			return err
		}
	}

	// 求值 tag
	var tag runtime.Value
	var err error
	if stmt.Tag != nil {
		tag, err = i.evalExpr(stmt.Tag)
		if err != nil {
			return err
		}
	}

	// 收集所有 case
	clauses := stmt.Body.List
	var defaultIdx = -1

	// 查找 default
	for idx, clause := range clauses {
		caseClause := clause.(*ast.CaseClause)
		if caseClause.List == nil {
			defaultIdx = idx
			break
		}
	}

	// 查找匹配的 case
	matchedIdx := -1
	for idx, clause := range clauses {
		caseClause := clause.(*ast.CaseClause)

		if caseClause.List == nil {
			continue // default case
		}

		// 检查是否匹配
		for _, expr := range caseClause.List {
			caseVal, err := i.evalExpr(expr)
			if err != nil {
				return err
			}

			if stmt.Tag == nil {
				// 表达式 switch
				if caseVal.Value.Bool() {
					matchedIdx = idx
					break
				}
			} else if reflect.DeepEqual(tag.Value.Interface(), caseVal.Value.Interface()) {
				matchedIdx = idx
				break
			}
		}

		if matchedIdx >= 0 {
			break
		}
	}

	// 如果没有匹配，使用 default
	if matchedIdx < 0 {
		matchedIdx = defaultIdx
	}

	// 执行匹配的 case（支持 fallthrough）
	if matchedIdx >= 0 {
		shouldFallthrough := false
		for idx := matchedIdx; idx < len(clauses); idx++ {
			if idx != matchedIdx && !shouldFallthrough {
				break
			}
			shouldFallthrough = false

			caseClause := clauses[idx].(*ast.CaseClause)
			for _, s := range caseClause.Body {
				if err := i.execStmt(s); err != nil {
					if _, ok := err.(*FallthroughError); ok {
						shouldFallthrough = true
						break
					}
					return err
				}
			}
		}
	}

	return nil
}

// execTypeSwitchStmt 执行类型 switch 语句
func (i *Interpreter) execTypeSwitchStmt(stmt *ast.TypeSwitchStmt) error {
	// 创建新作用域
	switchScope := runtime.NewScope(i.scope)
	oldScope := i.scope
	i.scope = switchScope
	defer func() {
		i.scope = oldScope
	}()

	// 执行初始化语句
	if stmt.Init != nil {
		if err := i.execStmt(stmt.Init); err != nil {
			return err
		}
	}

	// 获取要检查的值和可选的变量名
	var switchVal runtime.Value
	var varName string

	switch assign := stmt.Assign.(type) {
	case *ast.ExprStmt:
		// x.(type)
		if typeAssert, ok := assign.X.(*ast.TypeAssertExpr); ok {
			var err error
			switchVal, err = i.evalExpr(typeAssert.X)
			if err != nil {
				return err
			}
		}
	case *ast.AssignStmt:
		// v := x.(type)
		if len(assign.Lhs) > 0 {
			if ident, ok := assign.Lhs[0].(*ast.Ident); ok {
				varName = ident.Name
			}
		}
		if len(assign.Rhs) > 0 {
			if typeAssert, ok := assign.Rhs[0].(*ast.TypeAssertExpr); ok {
				var err error
				switchVal, err = i.evalExpr(typeAssert.X)
				if err != nil {
					return err
				}
			}
		}
	}

	// 获取实际类型
	actualType := switchVal.Value.Type()
	if switchVal.Value.Kind() == reflect.Interface && !switchVal.Value.IsNil() {
		actualType = switchVal.Value.Elem().Type()
	}

	// 遍历 case
	var defaultClause *ast.CaseClause
	for _, clause := range stmt.Body.List {
		caseClause := clause.(*ast.CaseClause)

		if caseClause.List == nil {
			// default case
			defaultClause = caseClause
			continue
		}

		// 检查类型是否匹配
		matched := false
		for _, typeExpr := range caseClause.List {
			caseType, err := i.resolveType(typeExpr)
			if err != nil {
				// 可能是 nil
				if ident, ok := typeExpr.(*ast.Ident); ok && ident.Name == "nil" {
					if switchVal.Value.Kind() == reflect.Interface && switchVal.Value.IsNil() {
						matched = true
						break
					}
					continue
				}
				return err
			}

			if actualType == caseType || actualType.AssignableTo(caseType) {
				matched = true
				break
			}
		}

		if matched {
			// 如果有变量名，设置变量
			if varName != "" {
				if switchVal.Value.Kind() == reflect.Interface && !switchVal.Value.IsNil() {
					i.scope.Set(varName, runtime.Value{
						Type:  switchVal.Value.Elem().Type(),
						Value: switchVal.Value.Elem(),
					})
				} else {
					i.scope.Set(varName, switchVal)
				}
			}

			// 执行 case 体
			for _, s := range caseClause.Body {
				if err := i.execStmt(s); err != nil {
					return err
				}
			}
			return nil
		}
	}

	// 执行 default case
	if defaultClause != nil {
		if varName != "" {
			i.scope.Set(varName, switchVal)
		}
		for _, s := range defaultClause.Body {
			if err := i.execStmt(s); err != nil {
				return err
			}
		}
	}

	return nil
}

// execSelectStmt 执行 select 语句
func (i *Interpreter) execSelectStmt(stmt *ast.SelectStmt) error {
	if stmt.Body == nil || len(stmt.Body.List) == 0 {
		// 空 select，永久阻塞
		select {}
	}

	// 收集所有 case
	var cases []reflect.SelectCase
	var commClauses []*ast.CommClause
	var defaultIdx = -1

	for idx, clause := range stmt.Body.List {
		commClause := clause.(*ast.CommClause)
		commClauses = append(commClauses, commClause)

		if commClause.Comm == nil {
			// default case
			defaultIdx = idx
			cases = append(cases, reflect.SelectCase{
				Dir: reflect.SelectDefault,
			})
			continue
		}

		switch comm := commClause.Comm.(type) {
		case *ast.SendStmt:
			// ch <- val
			ch, err := i.evalExpr(comm.Chan)
			if err != nil {
				return err
			}
			val, err := i.evalExpr(comm.Value)
			if err != nil {
				return err
			}
			cases = append(cases, reflect.SelectCase{
				Dir:  reflect.SelectSend,
				Chan: ch.Value,
				Send: val.Value,
			})

		case *ast.ExprStmt:
			// <-ch
			if unary, ok := comm.X.(*ast.UnaryExpr); ok && unary.Op == token.ARROW {
				ch, err := i.evalExpr(unary.X)
				if err != nil {
					return err
				}
				cases = append(cases, reflect.SelectCase{
					Dir:  reflect.SelectRecv,
					Chan: ch.Value,
				})
			}

		case *ast.AssignStmt:
			// v := <-ch 或 v, ok := <-ch
			if len(comm.Rhs) > 0 {
				if unary, ok := comm.Rhs[0].(*ast.UnaryExpr); ok && unary.Op == token.ARROW {
					ch, err := i.evalExpr(unary.X)
					if err != nil {
						return err
					}
					cases = append(cases, reflect.SelectCase{
						Dir:  reflect.SelectRecv,
						Chan: ch.Value,
					})
				}
			}
		}
	}

	// 如果只有 default，直接执行
	if len(cases) == 1 && defaultIdx == 0 {
		for _, s := range commClauses[0].Body {
			if err := i.execStmt(s); err != nil {
				return err
			}
		}
		return nil
	}

	// 执行 select
	chosen, recv, recvOK := reflect.Select(cases)
	commClause := commClauses[chosen]

	// 创建新作用域
	selectScope := runtime.NewScope(i.scope)
	oldScope := i.scope
	i.scope = selectScope
	defer func() {
		i.scope = oldScope
	}()

	// 处理接收赋值
	if commClause.Comm != nil {
		if assign, ok := commClause.Comm.(*ast.AssignStmt); ok {
			if len(assign.Lhs) > 0 {
				if ident, ok := assign.Lhs[0].(*ast.Ident); ok && ident.Name != "_" {
					i.scope.Set(ident.Name, runtime.Value{
						Type:  recv.Type(),
						Value: recv,
					})
				}
			}
			if len(assign.Lhs) > 1 {
				if ident, ok := assign.Lhs[1].(*ast.Ident); ok && ident.Name != "_" {
					i.scope.Set(ident.Name, runtime.Value{
						Type:  reflect.TypeOf(recvOK),
						Value: reflect.ValueOf(recvOK),
					})
				}
			}
		}
	}

	// 执行选中的 case 体
	for _, s := range commClause.Body {
		if err := i.execStmt(s); err != nil {
			return err
		}
	}

	return nil
}

// execGoStmt 执行 go 语句
func (i *Interpreter) execGoStmt(stmt *ast.GoStmt) error {
	// 在新的 goroutine 中执行
	go func() {
		_, _ = i.evalCallExpr(stmt.Call)
	}()
	return nil
}

// execDeferStmt 执行 defer 语句
func (i *Interpreter) execDeferStmt(stmt *ast.DeferStmt) error {
	// 捕获当前作用域
	capturedScope := i.scope

	// 创建延迟调用
	deferFn := func() error {
		oldScope := i.scope
		i.scope = capturedScope
		defer func() {
			i.scope = oldScope
		}()
		_, err := i.evalCallExpr(stmt.Call)
		return err
	}

	// 添加到 defer 栈
	i.defers = append(i.defers, deferCall{fn: deferFn})
	return nil
}

// execSendStmt 执行发送语句（ch <- val）
func (i *Interpreter) execSendStmt(stmt *ast.SendStmt) error {
	ch, err := i.evalExpr(stmt.Chan)
	if err != nil {
		return err
	}

	val, err := i.evalExpr(stmt.Value)
	if err != nil {
		return err
	}

	ch.Value.Send(val.Value)
	return nil
}

// execBranchStmt 执行分支语句（break, continue, goto, fallthrough）
func (i *Interpreter) execBranchStmt(stmt *ast.BranchStmt) error {
	switch stmt.Tok {
	case token.BREAK:
		return &BreakError{}
	case token.CONTINUE:
		return &ContinueError{}
	case token.GOTO:
		return fmt.Errorf("goto not supported")
	case token.FALLTHROUGH:
		return &FallthroughError{}
	}
	return nil
}

// BreakError 表示 break 语句
type BreakError struct{}

func (b *BreakError) Error() string {
	return "break"
}

// ContinueError 表示 continue 语句
type ContinueError struct{}

func (c *ContinueError) Error() string {
	return "continue"
}

// FallthroughError 表示 fallthrough 语句
type FallthroughError struct{}

func (f *FallthroughError) Error() string {
	return "fallthrough"
}
