package interpreter

import (
	"fmt"
	"go/ast"
	"reflect"

	"github.com/llyb120/goscript2/runtime"
)

// BoundMethod 表示一个绑定了 receiver 的方法
type BoundMethod struct {
	receiver runtime.Value
	method   *Function
}

// GenericFunction 表示一个泛型函数实例
type GenericFunction struct {
	fn       *Function
	typeArgs []reflect.Type
}

// evalCallExpr 求值函数调用表达式
func (i *Interpreter) evalCallExpr(expr *ast.CallExpr) (runtime.Value, error) {
	// 特殊处理 make, new 等内置函数
	if ident, ok := expr.Fun.(*ast.Ident); ok {
		switch ident.Name {
		case "make":
			return i.evalMake(expr.Args)
		case "new":
			return i.evalNew(expr.Args)
		}
	}

	// 求值函数
	fn, err := i.evalExpr(expr.Fun)
	if err != nil {
		return runtime.Value{}, err
	}

	// 检查是否是类型转换（如 string(bs), int(x) 等）
	if t, ok := fn.Value.Interface().(reflect.Type); ok {
		if len(expr.Args) != 1 {
			return runtime.Value{}, fmt.Errorf("type conversion requires exactly one argument")
		}
		arg, err := i.evalExpr(expr.Args[0])
		if err != nil {
			return runtime.Value{}, err
		}
		// 执行类型转换
		if arg.Value.Type().ConvertibleTo(t) {
			converted := arg.Value.Convert(t)
			return runtime.Value{
				Type:  converted.Type(),
				Value: converted,
			}, nil
		}
		return runtime.Value{}, fmt.Errorf("cannot convert %v to %v", arg.Type, t)
	}

	// 求值参数
	var args []runtime.Value
	for _, arg := range expr.Args {
		val, err := i.evalExpr(arg)
		if err != nil {
			return runtime.Value{}, err
		}
		args = append(args, val)
	}

	// 检查是否是内置函数或自定义函数
	if funcVal, ok := fn.Value.Interface().(*Function); ok {
		// 自定义函数
		results, err := funcVal.Call(args)
		if err != nil {
			return runtime.Value{}, err
		}

		// 处理多返回值
		if len(results) > 1 {
			var rvs []reflect.Value
			for _, r := range results {
				rvs = append(rvs, r.Value)
			}
			return runtime.Value{
				Type:  reflect.TypeOf(&MultiValue{}),
				Value: reflect.ValueOf(&MultiValue{Values: rvs}),
			}, nil
		}

		if len(results) > 0 {
			return results[0], nil
		}
		return runtime.Value{}, nil
	}

	// 检查是否是绑定方法
	if boundMethod, ok := fn.Value.Interface().(*BoundMethod); ok {
		// 将 receiver 作为第一个参数传递给方法
		allArgs := []runtime.Value{boundMethod.receiver}
		allArgs = append(allArgs, args...)

		results, err := boundMethod.method.CallWithReceiver(allArgs)
		if err != nil {
			return runtime.Value{}, err
		}

		// 处理多返回值
		if len(results) > 1 {
			var rvs []reflect.Value
			for _, r := range results {
				rvs = append(rvs, r.Value)
			}
			return runtime.Value{
				Type:  reflect.TypeOf(&MultiValue{}),
				Value: reflect.ValueOf(&MultiValue{Values: rvs}),
			}, nil
		}

		if len(results) > 0 {
			return results[0], nil
		}
		return runtime.Value{}, nil
	}

	// 检查是否是泛型函数
	if genericFn, ok := fn.Value.Interface().(*GenericFunction); ok {
		results, err := genericFn.fn.CallWithTypeArgs(args, genericFn.typeArgs)
		if err != nil {
			return runtime.Value{}, err
		}

		// 处理多返回值
		if len(results) > 1 {
			var rvs []reflect.Value
			for _, r := range results {
				rvs = append(rvs, r.Value)
			}
			return runtime.Value{
				Type:  reflect.TypeOf(&MultiValue{}),
				Value: reflect.ValueOf(&MultiValue{Values: rvs}),
			}, nil
		}

		if len(results) > 0 {
			return results[0], nil
		}
		return runtime.Value{}, nil
	}

	// 使用反射调用
	return i.callWithReflection(fn, args)
}

// evalMake 处理 make 函数
func (i *Interpreter) evalMake(args []ast.Expr) (runtime.Value, error) {
	if len(args) == 0 {
		return runtime.Value{}, fmt.Errorf("make requires at least one argument")
	}

	// 解析类型
	t, err := i.resolveType(args[0])
	if err != nil {
		return runtime.Value{}, err
	}

	// 根据类型创建值
	switch t.Kind() {
	case reflect.Slice:
		length := 0
		capacity := 0
		if len(args) > 1 {
			lenVal, err := i.evalExpr(args[1])
			if err != nil {
				return runtime.Value{}, err
			}
			length = int(lenVal.Value.Int())
			capacity = length
		}
		if len(args) > 2 {
			capVal, err := i.evalExpr(args[2])
			if err != nil {
				return runtime.Value{}, err
			}
			capacity = int(capVal.Value.Int())
		}
		slice := reflect.MakeSlice(t, length, capacity)
		return runtime.Value{
			Type:  t,
			Value: slice,
		}, nil

	case reflect.Map:
		m := reflect.MakeMap(t)
		return runtime.Value{
			Type:  t,
			Value: m,
		}, nil

	case reflect.Chan:
		bufSize := 0
		if len(args) > 1 {
			sizeVal, err := i.evalExpr(args[1])
			if err != nil {
				return runtime.Value{}, err
			}
			bufSize = int(sizeVal.Value.Int())
		}
		ch := reflect.MakeChan(t, bufSize)
		return runtime.Value{
			Type:  t,
			Value: ch,
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("make: unsupported type %v", t)
}

// evalNew 处理 new 函数
func (i *Interpreter) evalNew(args []ast.Expr) (runtime.Value, error) {
	if len(args) != 1 {
		return runtime.Value{}, fmt.Errorf("new requires exactly one argument")
	}

	t, err := i.resolveType(args[0])
	if err != nil {
		return runtime.Value{}, err
	}

	ptr := reflect.New(t)
	return runtime.Value{
		Type:  ptr.Type(),
		Value: ptr,
	}, nil
}

// callWithReflection 使用反射调用函数
func (i *Interpreter) callWithReflection(fn runtime.Value, args []runtime.Value) (runtime.Value, error) {
	if fn.Value.Kind() != reflect.Func {
		return runtime.Value{}, fmt.Errorf("cannot call non-function")
	}

	// 获取或创建类型缓存
	cached := i.env.TypeCache.Get(fn.Type)

	// 准备参数
	var callArgs []reflect.Value
	funcType := fn.Value.Type()

	// 检查参数数量
	numIn := funcType.NumIn()
	isVariadic := funcType.IsVariadic()

	if isVariadic {
		if len(args) < numIn-1 {
			return runtime.Value{}, fmt.Errorf("not enough arguments")
		}
	} else {
		if len(args) != numIn {
			return runtime.Value{}, fmt.Errorf("wrong number of arguments: got %d, want %d", len(args), numIn)
		}
	}

	// 转换参数类型
	for idx, arg := range args {
		var paramType reflect.Type
		if isVariadic && idx >= numIn-1 {
			// 可变参数
			paramType = funcType.In(numIn - 1).Elem()
		} else {
			paramType = funcType.In(idx)
		}

		// 转换参数
		var argVal reflect.Value
		if arg.Value.Type().AssignableTo(paramType) {
			argVal = arg.Value
		} else if arg.Value.Type().ConvertibleTo(paramType) {
			argVal = arg.Value.Convert(paramType)
		} else if paramType.Kind() == reflect.Func {
			// 尝试将解释器函数转换为原生函数类型
			converted, err := i.convertToNativeFunc(arg, paramType)
			if err != nil {
				return runtime.Value{}, fmt.Errorf("cannot convert argument %d from %v to %v: %v", idx, arg.Type, paramType, err)
			}
			argVal = converted
		} else {
			return runtime.Value{}, fmt.Errorf("cannot convert argument %d from %v to %v", idx, arg.Type, paramType)
		}

		callArgs = append(callArgs, argVal)
	}

	// 调用函数
	results := fn.Value.Call(callArgs)

	// 缓存已使用
	_ = cached

	// 如果有多个返回值，创建一个包装类型
	if len(results) > 1 {
		// 返回一个特殊的多值结构
		return runtime.Value{
			Type:  reflect.TypeOf(&MultiValue{}),
			Value: reflect.ValueOf(&MultiValue{Values: results}),
		}, nil
	}

	// 返回第一个结果（如果有）
	if len(results) > 0 {
		return runtime.Value{
			Type:  results[0].Type(),
			Value: results[0],
		}, nil
	}

	return runtime.Value{}, nil
}

// convertToNativeFunc 将解释器函数转换为原生 Go 函数类型
// 例如: 将 *Function 转换为 gin.HandlerFunc
func (i *Interpreter) convertToNativeFunc(arg runtime.Value, targetType reflect.Type) (reflect.Value, error) {
	// 检查是否是解释器函数
	fn, ok := arg.Value.Interface().(*Function)
	if !ok {
		return reflect.Value{}, fmt.Errorf("not an interpreter function")
	}

	// 创建一个匹配目标类型的函数
	// targetType 是目标函数类型，如 func(*gin.Context)
	wrappedFn := reflect.MakeFunc(targetType, func(args []reflect.Value) []reflect.Value {
		// 将 reflect.Value 参数转换为 runtime.Value
		var runtimeArgs []runtime.Value
		for _, arg := range args {
			runtimeArgs = append(runtimeArgs, runtime.Value{
				Type:  arg.Type(),
				Value: arg,
			})
		}

		// 调用解释器函数
		results, err := fn.Call(runtimeArgs)
		if err != nil {
			// 在包装函数中无法返回错误，打印错误信息
			fmt.Printf("Error calling interpreter function: %v\n", err)
		}

		// 转换返回值
		numOut := targetType.NumOut()
		outValues := make([]reflect.Value, numOut)

		for j := 0; j < numOut; j++ {
			if j < len(results) {
				outValues[j] = results[j].Value
			} else {
				// 返回零值
				outValues[j] = reflect.Zero(targetType.Out(j))
			}
		}

		return outValues
	})

	return wrappedFn, nil
}

// evalSelectorExpr 求值选择器表达式（a.b）
func (i *Interpreter) evalSelectorExpr(expr *ast.SelectorExpr) (runtime.Value, error) {
	// 求值左边
	left, err := i.evalExpr(expr.X)
	if err != nil {
		return runtime.Value{}, err
	}

	fieldName := expr.Sel.Name

	// 检查是否是脚本包选择器
	if scriptPkg, ok := left.Value.Interface().(*ScriptPackage); ok {
		// 脚本包函数
		if fn, ok := scriptPkg.Functions[fieldName]; ok {
			return runtime.Value{
				Type:  reflect.TypeOf(fn),
				Value: reflect.ValueOf(fn),
			}, nil
		}
		// 脚本包类型
		if t, ok := scriptPkg.Types[fieldName]; ok {
			return runtime.Value{
				Type:  reflect.TypeOf(t),
				Value: reflect.ValueOf(t),
			}, nil
		}
		// 脚本包变量
		if v, ok := scriptPkg.Variables[fieldName]; ok {
			return v, nil
		}
		return runtime.Value{}, fmt.Errorf("undefined: %s.%s", scriptPkg.Name, fieldName)
	}

	// 检查是否是原生 Package 选择器（从 import 导入的包）
	if pkg, ok := left.Value.Interface().(*runtime.Package); ok {
		// 包函数
		if fn, ok := pkg.Functions[fieldName]; ok {
			return runtime.Value{
				Type:  reflect.TypeOf(fn),
				Value: reflect.ValueOf(fn),
			}, nil
		}
		// 包类型
		if t, ok := pkg.Types[fieldName]; ok {
			return runtime.Value{
				Type:  reflect.TypeOf(t),
				Value: reflect.ValueOf(t),
			}, nil
		}
		// 包变量
		if v, ok := pkg.Variables[fieldName]; ok {
			return runtime.Value{
				Type:  reflect.TypeOf(v),
				Value: reflect.ValueOf(v),
			}, nil
		}
		// 包常量
		if c, ok := pkg.Constants[fieldName]; ok {
			return runtime.Value{
				Type:  reflect.TypeOf(c),
				Value: reflect.ValueOf(c),
			}, nil
		}
		return runtime.Value{}, fmt.Errorf("undefined field or method: %s", fieldName)
	}

	// 处理指针
	val := left.Value
	isPointer := val.Kind() == reflect.Ptr
	if isPointer && val.Elem().IsValid() {
		val = val.Elem()
	}

	// 获取类型缓存
	cached := i.env.TypeCache.Get(val.Type())

	// 尝试访问字段
	if val.Kind() == reflect.Struct {
		if fieldIdx, ok := cached.GetField(fieldName); ok {
			field := val.Field(fieldIdx)
			return runtime.Value{
				Type:  field.Type(),
				Value: field,
			}, nil
		}
	}

	// 尝试访问解释器中动态定义的方法
	if val.Kind() == reflect.Struct {
		// 获取类型名称（优先使用注册的名称）
		typeName := i.GetTypeName(val.Type())
		if methodSet, ok := i.methods[typeName]; ok {
			if method, ok := methodSet.methods[fieldName]; ok {
				// 返回一个绑定了 receiver 的方法包装
				boundMethod := &BoundMethod{
					receiver: left,
					method:   method,
				}
				return runtime.Value{
					Type:  reflect.TypeOf(boundMethod),
					Value: reflect.ValueOf(boundMethod),
				}, nil
			}
		}
	}

	// 尝试访问反射方法
	// 首先在原始值（可能是指针）上查找方法
	if method := left.Value.MethodByName(fieldName); method.IsValid() {
		return runtime.Value{
			Type:  method.Type(),
			Value: method,
		}, nil
	}

	// 如果原值不是指针，尝试获取指针类型的方法
	if !isPointer && left.Value.CanAddr() {
		ptrVal := left.Value.Addr()
		if method := ptrVal.MethodByName(fieldName); method.IsValid() {
			return runtime.Value{
				Type:  method.Type(),
				Value: method,
			}, nil
		}
	}

	// 如果原值是指针，尝试在解引用后的值上查找方法
	if isPointer && val.IsValid() {
		if method := val.MethodByName(fieldName); method.IsValid() {
			return runtime.Value{
				Type:  method.Type(),
				Value: method,
			}, nil
		}
	}

	// 尝试使用类型缓存（兼容旧代码）
	if method, ok := cached.GetMethod(fieldName); ok {
		methodVal := left.Value.Method(method.Index)
		return runtime.Value{
			Type:  methodVal.Type(),
			Value: methodVal,
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("undefined field or method: %s", fieldName)
}

// evalIndexExpr 求值索引表达式（a[i]）
func (i *Interpreter) evalIndexExpr(expr *ast.IndexExpr) (runtime.Value, error) {
	// 求值容器
	container, err := i.evalExpr(expr.X)
	if err != nil {
		return runtime.Value{}, err
	}

	// 检查是否是泛型函数实例化 func[T](...)
	// 如果 container 是函数，而 index 是类型，则是泛型实例化
	if fn, ok := container.Value.Interface().(*Function); ok {
		// 解析类型参数
		typeArg, err := i.resolveType(expr.Index)
		if err != nil {
			return runtime.Value{}, err
		}
		// 创建带类型参数的泛型函数实例
		genericFn := &GenericFunction{
			fn:       fn,
			typeArgs: []reflect.Type{typeArg},
		}
		return runtime.Value{
			Type:  reflect.TypeOf(genericFn),
			Value: reflect.ValueOf(genericFn),
		}, nil
	}

	// 求值索引
	index, err := i.evalExpr(expr.Index)
	if err != nil {
		return runtime.Value{}, err
	}

	// 根据容器类型进行索引
	switch container.Value.Kind() {
	case reflect.Array, reflect.Slice, reflect.String:
		// 数组、切片、字符串索引
		idx := int(index.Value.Int())
		if idx < 0 || idx >= container.Value.Len() {
			return runtime.Value{}, fmt.Errorf("index out of range")
		}
		elem := container.Value.Index(idx)
		return runtime.Value{
			Type:  elem.Type(),
			Value: elem,
		}, nil

	case reflect.Map:
		// Map 索引
		elem := container.Value.MapIndex(index.Value)
		if !elem.IsValid() {
			// 返回零值
			elem = reflect.Zero(container.Value.Type().Elem())
		}
		return runtime.Value{
			Type:  elem.Type(),
			Value: elem,
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("invalid index operation")
}

// evalIndexListExpr 求值泛型实例化表达式 func[T1, T2](...)
func (i *Interpreter) evalIndexListExpr(expr *ast.IndexListExpr) (runtime.Value, error) {
	// 求值函数
	fn, err := i.evalExpr(expr.X)
	if err != nil {
		return runtime.Value{}, err
	}

	// 解析所有类型参数
	var typeArgs []reflect.Type
	for _, idx := range expr.Indices {
		typeArg, err := i.resolveType(idx)
		if err != nil {
			return runtime.Value{}, err
		}
		typeArgs = append(typeArgs, typeArg)
	}

	// 检查是否是自定义函数
	if funcVal, ok := fn.Value.Interface().(*Function); ok {
		genericFn := &GenericFunction{
			fn:       funcVal,
			typeArgs: typeArgs,
		}
		return runtime.Value{
			Type:  reflect.TypeOf(genericFn),
			Value: reflect.ValueOf(genericFn),
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("cannot instantiate non-generic function")
}

// evalSliceExpr 求值切片表达式（a[i:j]）
func (i *Interpreter) evalSliceExpr(expr *ast.SliceExpr) (runtime.Value, error) {
	// 求值容器
	container, err := i.evalExpr(expr.X)
	if err != nil {
		return runtime.Value{}, err
	}

	// 求值下界
	low := 0
	if expr.Low != nil {
		lowVal, err := i.evalExpr(expr.Low)
		if err != nil {
			return runtime.Value{}, err
		}
		low = int(lowVal.Value.Int())
	}

	// 求值上界
	high := container.Value.Len()
	if expr.High != nil {
		highVal, err := i.evalExpr(expr.High)
		if err != nil {
			return runtime.Value{}, err
		}
		high = int(highVal.Value.Int())
	}

	// 三索引切片
	max := container.Value.Cap()
	if expr.Max != nil {
		maxVal, err := i.evalExpr(expr.Max)
		if err != nil {
			return runtime.Value{}, err
		}
		max = int(maxVal.Value.Int())
	}

	// 执行切片操作
	switch container.Value.Kind() {
	case reflect.Array, reflect.Slice, reflect.String:
		if low < 0 || high > container.Value.Len() || low > high {
			return runtime.Value{}, fmt.Errorf("slice bounds out of range")
		}

		var result reflect.Value
		if expr.Max != nil {
			// 三索引切片
			result = container.Value.Slice3(low, high, max)
		} else {
			result = container.Value.Slice(low, high)
		}

		return runtime.Value{
			Type:  result.Type(),
			Value: result,
		}, nil
	}

	return runtime.Value{}, fmt.Errorf("invalid slice operation")
}

// evalCompositeLit 求值复合字面量
func (i *Interpreter) evalCompositeLit(expr *ast.CompositeLit) (runtime.Value, error) {
	// 解析类型
	litType, err := i.resolveType(expr.Type)
	if err != nil {
		return runtime.Value{}, err
	}

	return i.evalCompositeLitWithType(expr, litType)
}

// evalCompositeLitWithType 使用指定类型求值复合字面量
func (i *Interpreter) evalCompositeLitWithType(expr *ast.CompositeLit, litType reflect.Type) (runtime.Value, error) {
	switch litType.Kind() {
	case reflect.Struct:
		return i.evalStructLit(litType, expr.Elts)
	case reflect.Slice:
		return i.evalSliceLit(litType, expr.Elts)
	case reflect.Array:
		return i.evalArrayLit(litType, expr.Elts)
	case reflect.Map:
		return i.evalMapLit(litType, expr.Elts)
	}

	return runtime.Value{}, fmt.Errorf("unsupported composite literal type: %v", litType)
}

// evalStructLit 求值结构体字面量
func (i *Interpreter) evalStructLit(structType reflect.Type, elts []ast.Expr) (runtime.Value, error) {
	structVal := reflect.New(structType).Elem()

	for _, elt := range elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			// 字段: 值
			fieldName := kv.Key.(*ast.Ident).Name
			val, err := i.evalExpr(kv.Value)
			if err != nil {
				return runtime.Value{}, err
			}

			field := structVal.FieldByName(fieldName)
			if !field.IsValid() {
				return runtime.Value{}, fmt.Errorf("unknown field: %s", fieldName)
			}

			if val.Value.Type().AssignableTo(field.Type()) {
				field.Set(val.Value)
			} else if val.Value.Type().ConvertibleTo(field.Type()) {
				field.Set(val.Value.Convert(field.Type()))
			} else {
				return runtime.Value{}, fmt.Errorf("cannot assign %v to field %s of type %v", val.Type, fieldName, field.Type())
			}
		}
	}

	return runtime.Value{
		Type:  structType,
		Value: structVal,
	}, nil
}

// evalSliceLit 求值切片字面量
func (i *Interpreter) evalSliceLit(sliceType reflect.Type, elts []ast.Expr) (runtime.Value, error) {
	sliceVal := reflect.MakeSlice(sliceType, len(elts), len(elts))
	elemType := sliceType.Elem()

	for idx, elt := range elts {
		var val runtime.Value
		var err error

		// 检查是否是没有类型的复合字面量
		if compLit, ok := elt.(*ast.CompositeLit); ok && compLit.Type == nil {
			// 使用切片的元素类型
			val, err = i.evalCompositeLitWithType(compLit, elemType)
		} else {
			val, err = i.evalExpr(elt)
		}

		if err != nil {
			return runtime.Value{}, err
		}

		elem := sliceVal.Index(idx)
		if val.Value.Type().AssignableTo(elem.Type()) {
			elem.Set(val.Value)
		} else if val.Value.Type().ConvertibleTo(elem.Type()) {
			elem.Set(val.Value.Convert(elem.Type()))
		} else {
			return runtime.Value{}, fmt.Errorf("cannot assign %v to slice element of type %v", val.Type, elem.Type())
		}
	}

	return runtime.Value{
		Type:  sliceType,
		Value: sliceVal,
	}, nil
}

// evalArrayLit 求值数组字面量
func (i *Interpreter) evalArrayLit(arrayType reflect.Type, elts []ast.Expr) (runtime.Value, error) {
	arrayVal := reflect.New(arrayType).Elem()

	for idx, elt := range elts {
		if idx >= arrayType.Len() {
			return runtime.Value{}, fmt.Errorf("array index out of bounds")
		}

		val, err := i.evalExpr(elt)
		if err != nil {
			return runtime.Value{}, err
		}

		elem := arrayVal.Index(idx)
		if val.Value.Type().AssignableTo(elem.Type()) {
			elem.Set(val.Value)
		} else if val.Value.Type().ConvertibleTo(elem.Type()) {
			elem.Set(val.Value.Convert(elem.Type()))
		}
	}

	return runtime.Value{
		Type:  arrayType,
		Value: arrayVal,
	}, nil
}

// evalMapLit 求值 Map 字面量
func (i *Interpreter) evalMapLit(mapType reflect.Type, elts []ast.Expr) (runtime.Value, error) {
	mapVal := reflect.MakeMap(mapType)

	for _, elt := range elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return runtime.Value{}, fmt.Errorf("invalid map literal element")
		}

		key, err := i.evalExpr(kv.Key)
		if err != nil {
			return runtime.Value{}, err
		}

		val, err := i.evalExpr(kv.Value)
		if err != nil {
			return runtime.Value{}, err
		}

		// 转换 key
		keyVal := key.Value
		if !keyVal.Type().AssignableTo(mapType.Key()) {
			if keyVal.Type().ConvertibleTo(mapType.Key()) {
				keyVal = keyVal.Convert(mapType.Key())
			} else {
				return runtime.Value{}, fmt.Errorf("cannot use %v as map key type %v", key.Type, mapType.Key())
			}
		}

		// 转换 value
		valVal := val.Value
		if !valVal.Type().AssignableTo(mapType.Elem()) {
			if valVal.Type().ConvertibleTo(mapType.Elem()) {
				valVal = valVal.Convert(mapType.Elem())
			} else {
				return runtime.Value{}, fmt.Errorf("cannot use %v as map value type %v", val.Type, mapType.Elem())
			}
		}

		mapVal.SetMapIndex(keyVal, valVal)
	}

	return runtime.Value{
		Type:  mapType,
		Value: mapVal,
	}, nil
}

// evalFuncLit 求值函数字面量
func (i *Interpreter) evalFuncLit(expr *ast.FuncLit) (runtime.Value, error) {
	funcValue := &Function{
		decl: &ast.FuncDecl{
			Type: expr.Type,
			Body: expr.Body,
		},
		interpreter: i,
		closure:     i.scope,
	}

	return runtime.Value{
		Type:  reflect.TypeOf(funcValue),
		Value: reflect.ValueOf(funcValue),
	}, nil
}
