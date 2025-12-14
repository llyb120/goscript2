package interpreter

import (
	"fmt"
	"go/ast"
	"go/token"
	"reflect"
	"strconv"

	"github.com/llyb120/goscript2/runtime"
)

// evalExpr 求值表达式
func (i *Interpreter) evalExpr(expr ast.Expr) (runtime.Value, error) {
	if expr == nil {
		return runtime.Value{}, fmt.Errorf("nil expression")
	}

	switch e := expr.(type) {
	case *ast.BasicLit:
		return i.evalBasicLit(e)
	case *ast.Ident:
		return i.evalIdent(e)
	case *ast.BinaryExpr:
		return i.evalBinaryExpr(e)
	case *ast.UnaryExpr:
		return i.evalUnaryExpr(e)
	case *ast.CallExpr:
		return i.evalCallExpr(e)
	case *ast.SelectorExpr:
		return i.evalSelectorExpr(e)
	case *ast.IndexExpr:
		return i.evalIndexExpr(e)
	case *ast.IndexListExpr:
		// 泛型实例化表达式 func[T1, T2]
		return i.evalIndexListExpr(e)
	case *ast.SliceExpr:
		return i.evalSliceExpr(e)
	case *ast.CompositeLit:
		return i.evalCompositeLit(e)
	case *ast.FuncLit:
		return i.evalFuncLit(e)
	case *ast.ParenExpr:
		return i.evalExpr(e.X)
	case *ast.StarExpr:
		return i.evalStarExpr(e)
	case *ast.TypeAssertExpr:
		return i.evalTypeAssertExpr(e)
	default:
		return runtime.Value{}, fmt.Errorf("unsupported expression type: %T", expr)
	}
}

// evalBasicLit 求值基本字面量
func (i *Interpreter) evalBasicLit(lit *ast.BasicLit) (runtime.Value, error) {
	switch lit.Kind {
	case token.INT:
		val, err := strconv.ParseInt(lit.Value, 0, 64)
		if err != nil {
			return runtime.Value{}, err
		}
		return runtime.Value{
			Type:  reflect.TypeOf(int(val)),
			Value: reflect.ValueOf(int(val)),
		}, nil

	case token.FLOAT:
		val, err := strconv.ParseFloat(lit.Value, 64)
		if err != nil {
			return runtime.Value{}, err
		}
		return runtime.Value{
			Type:  reflect.TypeOf(val),
			Value: reflect.ValueOf(val),
		}, nil

	case token.STRING:
		val, err := strconv.Unquote(lit.Value)
		if err != nil {
			return runtime.Value{}, err
		}
		return runtime.Value{
			Type:  reflect.TypeOf(val),
			Value: reflect.ValueOf(val),
		}, nil

	case token.CHAR:
		val, err := strconv.Unquote(lit.Value)
		if err != nil {
			return runtime.Value{}, err
		}
		if len(val) > 0 {
			r := rune(val[0])
			return runtime.Value{
				Type:  reflect.TypeOf(r),
				Value: reflect.ValueOf(r),
			}, nil
		}

	case token.IMAG:
		// 复数
		val, err := strconv.ParseFloat(lit.Value[:len(lit.Value)-1], 64)
		if err != nil {
			return runtime.Value{}, err
		}
		c := complex(0, val)
		return runtime.Value{
			Type:  reflect.TypeOf(c),
			Value: reflect.ValueOf(c),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("unsupported literal kind: %v", lit.Kind)
}

// evalIdent 求值标识符
func (i *Interpreter) evalIdent(ident *ast.Ident) (runtime.Value, error) {
	// 检查是否是内置常量
	switch ident.Name {
	case "true":
		return runtime.Value{
			Type:  reflect.TypeOf(true),
			Value: reflect.ValueOf(true),
		}, nil
	case "false":
		return runtime.Value{
			Type:  reflect.TypeOf(false),
			Value: reflect.ValueOf(false),
		}, nil
	case "nil":
		return runtime.Value{
			Type:  nil,
			Value: reflect.ValueOf(nil),
		}, nil
	}

	// 从作用域获取
	val, ok := i.scope.Get(ident.Name)
	if ok {
		return val, nil
	}

	// 尝试解析为类型（用于类型转换，如 string(bs)）
	t, err := i.resolveBasicType(ident.Name)
	if err == nil {
		return runtime.Value{
			Type:  reflect.TypeOf(t),
			Value: reflect.ValueOf(t),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("undefined: %s", ident.Name)
}

// evalBinaryExpr 求值二元表达式
func (i *Interpreter) evalBinaryExpr(expr *ast.BinaryExpr) (runtime.Value, error) {
	left, err := i.evalExpr(expr.X)
	if err != nil {
		return runtime.Value{}, err
	}

	right, err := i.evalExpr(expr.Y)
	if err != nil {
		return runtime.Value{}, err
	}

	return i.evalBinaryOp(left, right, expr.Op)
}

// evalBinaryOp 执行二元操作
func (i *Interpreter) evalBinaryOp(left, right runtime.Value, op token.Token) (runtime.Value, error) {
	// 转换为 interface{} 以便操作
	lv := left.Value.Interface()
	rv := right.Value.Interface()

	switch op {
	case token.ADD:
		return i.evalAdd(left, right)
	case token.SUB:
		return i.evalSub(left, right)
	case token.MUL:
		return i.evalMul(left, right)
	case token.QUO:
		return i.evalQuo(left, right)
	case token.REM:
		return i.evalRem(left, right)
	case token.EQL:
		result := reflect.DeepEqual(lv, rv)
		return runtime.Value{
			Type:  reflect.TypeOf(result),
			Value: reflect.ValueOf(result),
		}, nil
	case token.NEQ:
		result := !reflect.DeepEqual(lv, rv)
		return runtime.Value{
			Type:  reflect.TypeOf(result),
			Value: reflect.ValueOf(result),
		}, nil
	case token.LSS:
		return i.evalLess(left, right)
	case token.GTR:
		return i.evalGreater(left, right)
	case token.LEQ:
		return i.evalLessEqual(left, right)
	case token.GEQ:
		return i.evalGreaterEqual(left, right)
	case token.LAND:
		lb, lok := lv.(bool)
		rb, rok := rv.(bool)
		if !lok || !rok {
			return runtime.Value{}, fmt.Errorf("invalid operands for &&")
		}
		result := lb && rb
		return runtime.Value{
			Type:  reflect.TypeOf(result),
			Value: reflect.ValueOf(result),
		}, nil
	case token.LOR:
		lb, lok := lv.(bool)
		rb, rok := rv.(bool)
		if !lok || !rok {
			return runtime.Value{}, fmt.Errorf("invalid operands for ||")
		}
		result := lb || rb
		return runtime.Value{
			Type:  reflect.TypeOf(result),
			Value: reflect.ValueOf(result),
		}, nil

	case token.AND: // 位与 &
		return i.evalBitAnd(left, right)
	case token.OR: // 位或 |
		return i.evalBitOr(left, right)
	case token.XOR: // 位异或 ^
		return i.evalBitXor(left, right)
	case token.SHL: // 左移 <<
		return i.evalShiftLeft(left, right)
	case token.SHR: // 右移 >>
		return i.evalShiftRight(left, right)
	case token.AND_NOT: // 位清除 &^
		return i.evalBitAndNot(left, right)
	}

	return runtime.Value{}, fmt.Errorf("unsupported binary operator: %v", op)
}

// 算术运算辅助函数
func (i *Interpreter) evalAdd(left, right runtime.Value) (runtime.Value, error) {
	// 字符串拼接
	if left.Type.Kind() == reflect.String && right.Type.Kind() == reflect.String {
		result := left.Value.String() + right.Value.String()
		return runtime.Value{
			Type:  reflect.TypeOf(result),
			Value: reflect.ValueOf(result),
		}, nil
	}

	// 数值加法
	lv, rv, err := convertToSameNumericType(left, right)
	if err != nil {
		return runtime.Value{}, err
	}

	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result := lv.Int() + rv.Int()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		result := lv.Uint() + rv.Uint()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Float32, reflect.Float64:
		result := lv.Float() + rv.Float()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("invalid operands for +")
}

func (i *Interpreter) evalSub(left, right runtime.Value) (runtime.Value, error) {
	lv, rv, err := convertToSameNumericType(left, right)
	if err != nil {
		return runtime.Value{}, err
	}

	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result := lv.Int() - rv.Int()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		result := lv.Uint() - rv.Uint()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Float32, reflect.Float64:
		result := lv.Float() - rv.Float()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("invalid operands for -")
}

func (i *Interpreter) evalMul(left, right runtime.Value) (runtime.Value, error) {
	lv, rv, err := convertToSameNumericType(left, right)
	if err != nil {
		return runtime.Value{}, err
	}

	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result := lv.Int() * rv.Int()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		result := lv.Uint() * rv.Uint()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Float32, reflect.Float64:
		result := lv.Float() * rv.Float()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("invalid operands for *")
}

func (i *Interpreter) evalQuo(left, right runtime.Value) (runtime.Value, error) {
	lv, rv, err := convertToSameNumericType(left, right)
	if err != nil {
		return runtime.Value{}, err
	}

	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if rv.Int() == 0 {
			return runtime.Value{}, fmt.Errorf("division by zero")
		}
		result := lv.Int() / rv.Int()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if rv.Uint() == 0 {
			return runtime.Value{}, fmt.Errorf("division by zero")
		}
		result := lv.Uint() / rv.Uint()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Float32, reflect.Float64:
		result := lv.Float() / rv.Float()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("invalid operands for /")
}

func (i *Interpreter) evalRem(left, right runtime.Value) (runtime.Value, error) {
	lv, rv, err := convertToSameNumericType(left, right)
	if err != nil {
		return runtime.Value{}, err
	}

	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if rv.Int() == 0 {
			return runtime.Value{}, fmt.Errorf("division by zero")
		}
		result := lv.Int() % rv.Int()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if rv.Uint() == 0 {
			return runtime.Value{}, fmt.Errorf("division by zero")
		}
		result := lv.Uint() % rv.Uint()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("invalid operands for %%")
}

// 比较运算辅助函数
func (i *Interpreter) evalLess(left, right runtime.Value) (runtime.Value, error) {
	lv, rv, err := convertToSameNumericType(left, right)
	if err != nil {
		return runtime.Value{}, err
	}

	var result bool
	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result = lv.Int() < rv.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		result = lv.Uint() < rv.Uint()
	case reflect.Float32, reflect.Float64:
		result = lv.Float() < rv.Float()
	case reflect.String:
		result = lv.String() < rv.String()
	default:
		return runtime.Value{}, fmt.Errorf("invalid operands for <")
	}

	return runtime.Value{
		Type:  reflect.TypeOf(result),
		Value: reflect.ValueOf(result),
	}, nil
}

func (i *Interpreter) evalGreater(left, right runtime.Value) (runtime.Value, error) {
	lv, rv, err := convertToSameNumericType(left, right)
	if err != nil {
		return runtime.Value{}, err
	}

	var result bool
	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result = lv.Int() > rv.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		result = lv.Uint() > rv.Uint()
	case reflect.Float32, reflect.Float64:
		result = lv.Float() > rv.Float()
	case reflect.String:
		result = lv.String() > rv.String()
	default:
		return runtime.Value{}, fmt.Errorf("invalid operands for >")
	}

	return runtime.Value{
		Type:  reflect.TypeOf(result),
		Value: reflect.ValueOf(result),
	}, nil
}

func (i *Interpreter) evalLessEqual(left, right runtime.Value) (runtime.Value, error) {
	lv, rv, err := convertToSameNumericType(left, right)
	if err != nil {
		return runtime.Value{}, err
	}

	var result bool
	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result = lv.Int() <= rv.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		result = lv.Uint() <= rv.Uint()
	case reflect.Float32, reflect.Float64:
		result = lv.Float() <= rv.Float()
	case reflect.String:
		result = lv.String() <= rv.String()
	default:
		return runtime.Value{}, fmt.Errorf("invalid operands for <=")
	}

	return runtime.Value{
		Type:  reflect.TypeOf(result),
		Value: reflect.ValueOf(result),
	}, nil
}

func (i *Interpreter) evalGreaterEqual(left, right runtime.Value) (runtime.Value, error) {
	lv, rv, err := convertToSameNumericType(left, right)
	if err != nil {
		return runtime.Value{}, err
	}

	var result bool
	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result = lv.Int() >= rv.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		result = lv.Uint() >= rv.Uint()
	case reflect.Float32, reflect.Float64:
		result = lv.Float() >= rv.Float()
	case reflect.String:
		result = lv.String() >= rv.String()
	default:
		return runtime.Value{}, fmt.Errorf("invalid operands for >=")
	}

	return runtime.Value{
		Type:  reflect.TypeOf(result),
		Value: reflect.ValueOf(result),
	}, nil
}

// convertToSameNumericType 将两个值转换为相同的数值类型
func convertToSameNumericType(left, right runtime.Value) (reflect.Value, reflect.Value, error) {
	lv := left.Value
	rv := right.Value

	// 如果类型相同，直接返回
	if lv.Type() == rv.Type() {
		return lv, rv, nil
	}

	// 尝试转换为相同类型
	if lv.Type().ConvertibleTo(rv.Type()) {
		lv = lv.Convert(rv.Type())
	} else if rv.Type().ConvertibleTo(lv.Type()) {
		rv = rv.Convert(lv.Type())
	} else {
		return reflect.Value{}, reflect.Value{}, fmt.Errorf("incompatible types: %v and %v", lv.Type(), rv.Type())
	}

	return lv, rv, nil
}

// evalUnaryExpr 求值一元表达式
func (i *Interpreter) evalUnaryExpr(expr *ast.UnaryExpr) (runtime.Value, error) {
	val, err := i.evalExpr(expr.X)
	if err != nil {
		return runtime.Value{}, err
	}

	switch expr.Op {
	case token.SUB: // -x
		switch val.Value.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			result := -val.Value.Int()
			return runtime.Value{
				Type:  val.Type,
				Value: reflect.ValueOf(result).Convert(val.Type),
			}, nil
		case reflect.Float32, reflect.Float64:
			result := -val.Value.Float()
			return runtime.Value{
				Type:  val.Type,
				Value: reflect.ValueOf(result).Convert(val.Type),
			}, nil
		}

	case token.NOT: // !x
		if val.Value.Kind() == reflect.Bool {
			result := !val.Value.Bool()
			return runtime.Value{
				Type:  reflect.TypeOf(result),
				Value: reflect.ValueOf(result),
			}, nil
		}

	case token.XOR: // ^x (位取反)
		switch val.Value.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			result := ^val.Value.Int()
			return runtime.Value{
				Type:  val.Type,
				Value: reflect.ValueOf(result).Convert(val.Type),
			}, nil
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			result := ^val.Value.Uint()
			return runtime.Value{
				Type:  val.Type,
				Value: reflect.ValueOf(result).Convert(val.Type),
			}, nil
		}

	case token.AND: // &x (取地址)
		// 如果值可寻址，返回其真实地址
		if val.IsAddressable && val.Value.CanAddr() {
			ptr := val.Value.Addr()
			return runtime.Value{
				Type:  ptr.Type(),
				Value: ptr,
			}, nil
		}
		// 否则创建新的指针（副本）
		ptr := reflect.New(val.Type)
		ptr.Elem().Set(val.Value)
		return runtime.Value{
			Type:  ptr.Type(),
			Value: ptr,
		}, nil

	case token.ARROW: // <-x (channel 接收)
		if val.Value.Kind() != reflect.Chan {
			return runtime.Value{}, fmt.Errorf("cannot receive from non-channel")
		}
		received, ok := val.Value.Recv()
		if !ok {
			return runtime.Value{}, fmt.Errorf("channel closed")
		}
		return runtime.Value{
			Type:  received.Type(),
			Value: received,
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("unsupported unary operator: %v", expr.Op)
}

// evalStarExpr 求值解引用表达式
func (i *Interpreter) evalStarExpr(expr *ast.StarExpr) (runtime.Value, error) {
	val, err := i.evalExpr(expr.X)
	if err != nil {
		return runtime.Value{}, err
	}

	if val.Value.Kind() != reflect.Ptr {
		return runtime.Value{}, fmt.Errorf("cannot dereference non-pointer")
	}

	elem := val.Value.Elem()
	return runtime.Value{
		Type:  elem.Type(),
		Value: elem,
	}, nil
}

// evalTypeAssertExpr 求值类型断言表达式
func (i *Interpreter) evalTypeAssertExpr(expr *ast.TypeAssertExpr) (runtime.Value, error) {
	val, err := i.evalExpr(expr.X)
	if err != nil {
		return runtime.Value{}, err
	}

	if expr.Type == nil {
		// x.(type) 只能在 type switch 中使用
		return runtime.Value{}, fmt.Errorf("use of .(type) outside type switch")
	}

	targetType, err := i.resolveType(expr.Type)
	if err != nil {
		return runtime.Value{}, err
	}

	// 尝试类型断言
	if val.Value.Type().AssignableTo(targetType) {
		return runtime.Value{
			Type:  targetType,
			Value: val.Value.Convert(targetType),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("type assertion failed: %v is not %v", val.Type, targetType)
}

// evalBitAnd 位与运算
func (i *Interpreter) evalBitAnd(left, right runtime.Value) (runtime.Value, error) {
	lv, rv, err := convertToSameNumericType(left, right)
	if err != nil {
		return runtime.Value{}, err
	}

	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result := lv.Int() & rv.Int()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		result := lv.Uint() & rv.Uint()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("invalid operands for &")
}

// evalBitOr 位或运算
func (i *Interpreter) evalBitOr(left, right runtime.Value) (runtime.Value, error) {
	lv, rv, err := convertToSameNumericType(left, right)
	if err != nil {
		return runtime.Value{}, err
	}

	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result := lv.Int() | rv.Int()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		result := lv.Uint() | rv.Uint()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("invalid operands for |")
}

// evalBitXor 位异或运算
func (i *Interpreter) evalBitXor(left, right runtime.Value) (runtime.Value, error) {
	lv, rv, err := convertToSameNumericType(left, right)
	if err != nil {
		return runtime.Value{}, err
	}

	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result := lv.Int() ^ rv.Int()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		result := lv.Uint() ^ rv.Uint()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("invalid operands for ^")
}

// evalShiftLeft 左移运算
func (i *Interpreter) evalShiftLeft(left, right runtime.Value) (runtime.Value, error) {
	lv := left.Value
	rv := right.Value

	// 右操作数必须是无符号整数或可以转换为无符号整数
	var shift uint64
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		shift = uint64(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		shift = rv.Uint()
	default:
		return runtime.Value{}, fmt.Errorf("invalid shift amount type")
	}

	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result := lv.Int() << shift
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		result := lv.Uint() << shift
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("invalid operands for <<")
}

// evalShiftRight 右移运算
func (i *Interpreter) evalShiftRight(left, right runtime.Value) (runtime.Value, error) {
	lv := left.Value
	rv := right.Value

	// 右操作数必须是无符号整数或可以转换为无符号整数
	var shift uint64
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		shift = uint64(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		shift = rv.Uint()
	default:
		return runtime.Value{}, fmt.Errorf("invalid shift amount type")
	}

	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result := lv.Int() >> shift
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		result := lv.Uint() >> shift
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("invalid operands for >>")
}

// evalBitAndNot 位清除运算
func (i *Interpreter) evalBitAndNot(left, right runtime.Value) (runtime.Value, error) {
	lv, rv, err := convertToSameNumericType(left, right)
	if err != nil {
		return runtime.Value{}, err
	}

	switch lv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		result := lv.Int() &^ rv.Int()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		result := lv.Uint() &^ rv.Uint()
		return runtime.Value{
			Type:  lv.Type(),
			Value: reflect.ValueOf(result).Convert(lv.Type()),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("invalid operands for &^")
}
