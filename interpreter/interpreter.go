package interpreter

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"strconv"
	"strings"

	"github.com/llyb120/goscript2/runtime"
)

// Interpreter Go 解释器
type Interpreter struct {
	env        *runtime.Environment
	fset       *token.FileSet
	scope      *runtime.Scope
	defers     []deferCall               // defer 调用栈
	methods    map[string]*MethodSet     // 类型名 -> 方法集
	typeNames  map[reflect.Type]string   // 类型 -> 类型名的映射
	scriptPkgs map[string]*ScriptPackage // 脚本包：路径 -> 包
	currentPkg string                    // 当前正在执行的包名
}

// deferCall 表示一个延迟调用
type deferCall struct {
	fn func() error
}

// MethodSet 存储类型的方法
type MethodSet struct {
	methods map[string]*Function
}

// NewMethodSet 创建方法集
func NewMethodSet() *MethodSet {
	return &MethodSet{
		methods: make(map[string]*Function),
	}
}

// ScriptPackage 表示一个解释执行的脚本包
type ScriptPackage struct {
	Name      string                   // 包名
	Path      string                   // 导入路径
	Functions map[string]*Function     // 导出的函数
	Variables map[string]runtime.Value // 导出的变量
	Types     map[string]reflect.Type  // 导出的类型
	Scope     *runtime.Scope           // 包作用域
}

// NewScriptPackage 创建脚本包
func NewScriptPackage(name, path string) *ScriptPackage {
	return &ScriptPackage{
		Name:      name,
		Path:      path,
		Functions: make(map[string]*Function),
		Variables: make(map[string]runtime.Value),
		Types:     make(map[string]reflect.Type),
		Scope:     runtime.NewScope(nil),
	}
}

// MultiValue 表示多返回值
type MultiValue struct {
	Values []reflect.Value
}

// New 创建新的解释器
func New() *Interpreter {
	env := runtime.NewEnvironment()
	return &Interpreter{
		env:        env,
		fset:       token.NewFileSet(),
		scope:      env.GlobalScope,
		methods:    make(map[string]*MethodSet),
		typeNames:  make(map[reflect.Type]string),
		scriptPkgs: make(map[string]*ScriptPackage),
		currentPkg: "main",
	}
}

// Eval 执行 Go 代码
func (i *Interpreter) Eval(code string) (interface{}, error) {
	return i.EvalWithPath(code, "")
}

// EvalWithPath 执行 Go 代码并指定包路径
func (i *Interpreter) EvalWithPath(code string, pkgPath string) (interface{}, error) {
	// 解析代码
	file, err := parser.ParseFile(i.fset, "", code, parser.AllErrors)
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	// 获取包名
	pkgName := "main"
	if file.Name != nil {
		pkgName = file.Name.Name
	}

	// 如果不是 main 包，注册为脚本包
	if pkgName != "main" && pkgPath != "" {
		// 创建或获取脚本包
		scriptPkg, exists := i.scriptPkgs[pkgPath]
		if !exists {
			scriptPkg = NewScriptPackage(pkgName, pkgPath)
			i.scriptPkgs[pkgPath] = scriptPkg
		}

		// 保存当前状态
		oldScope := i.scope
		oldPkg := i.currentPkg

		// 切换到包作用域
		i.scope = scriptPkg.Scope
		i.currentPkg = pkgName

		// 执行文件中的所有声明
		for _, decl := range file.Decls {
			if err := i.execDecl(decl); err != nil {
				i.scope = oldScope
				i.currentPkg = oldPkg
				return nil, err
			}
		}

		// 收集导出的符号（首字母大写的）
		i.collectExports(scriptPkg)

		// 恢复状态
		i.scope = oldScope
		i.currentPkg = oldPkg

		return nil, nil
	}

	// main 包直接执行
	for _, decl := range file.Decls {
		if err := i.execDecl(decl); err != nil {
			return nil, err
		}
	}

	return nil, nil
}

// collectExports 收集包中导出的符号
func (i *Interpreter) collectExports(pkg *ScriptPackage) {
	// 遍历包作用域中的所有变量
	pkg.Scope.ForEach(func(name string, val runtime.Value) {
		// 只导出首字母大写的符号
		if len(name) > 0 && name[0] >= 'A' && name[0] <= 'Z' {
			// 检查是否是函数
			if fn, ok := val.Value.Interface().(*Function); ok {
				pkg.Functions[name] = fn
			} else if t, ok := val.Value.Interface().(reflect.Type); ok {
				pkg.Types[name] = t
			} else {
				pkg.Variables[name] = val
			}
		}
	})
}

// EvalExpr 执行单个表达式
func (i *Interpreter) EvalExpr(expr string) (interface{}, error) {
	exprNode, err := parser.ParseExpr(expr)
	if err != nil {
		return nil, fmt.Errorf("parse expression error: %w", err)
	}

	val, err := i.evalExpr(exprNode)
	if err != nil {
		return nil, err
	}

	// 检查是否是有效的值
	if !val.Value.IsValid() {
		return nil, nil
	}

	return val.Value.Interface(), nil
}

// EvalExprWithArgs 执行表达式并传入参数
// args 是一个 map，key 是变量名，value 是变量值
// 示例: inter.EvalExprWithArgs("a + b", map[string]interface{}{"a": 1, "b": 2})
func (i *Interpreter) EvalExprWithArgs(expr string, args map[string]interface{}) (interface{}, error) {
	// 创建新作用域
	evalScope := runtime.NewScope(i.scope)

	// 将参数添加到作用域
	for name, value := range args {
		rv := reflect.ValueOf(value)
		evalScope.Set(name, runtime.Value{
			Type:  rv.Type(),
			Value: rv,
		})
	}

	// 保存当前作用域
	oldScope := i.scope
	i.scope = evalScope
	defer func() { i.scope = oldScope }()

	// 解析并执行表达式
	exprNode, err := parser.ParseExpr(expr)
	if err != nil {
		return nil, fmt.Errorf("parse expression error: %w", err)
	}

	val, err := i.evalExpr(exprNode)
	if err != nil {
		return nil, err
	}

	// 检查是否是有效的值
	if !val.Value.IsValid() {
		return nil, nil
	}

	return val.Value.Interface(), nil
}

// BindValue 绑定一个值到全局作用域
// 示例: inter.BindValue("count", 42)
func (i *Interpreter) BindValue(name string, value interface{}) {
	rv := reflect.ValueOf(value)
	i.scope.Set(name, runtime.Value{
		Type:  rv.Type(),
		Value: rv,
	})
}

// BindType 绑定一个类型到全局作用域
// 用法: inter.BindType("MyStruct", reflect.TypeOf(MyStruct{}))
func (i *Interpreter) BindType(name string, t reflect.Type) {
	i.scope.Set(name, runtime.Value{
		Type:  reflect.TypeOf(t),
		Value: reflect.ValueOf(t),
	})
	// 注册类型名映射
	i.typeNames[t] = name
}

// BindStruct 绑定一个结构体实例到全局作用域（可寻址，支持 & 取地址）
// 用法: inter.BindStruct("config", &myConfigStruct)
// 注意: 传入指针可保持与原结构体的同步
func (i *Interpreter) BindStruct(name string, value interface{}) {
	rv := reflect.ValueOf(value)
	// 如果是指针，保持可寻址性
	if rv.Kind() == reflect.Ptr {
		i.scope.Set(name, runtime.Value{
			Type:          rv.Elem().Type(),
			Value:         rv.Elem(),
			IsAddressable: true,
		})
		// 注册类型名
		i.typeNames[rv.Elem().Type()] = name
	} else {
		// 创建可寻址的副本
		ptr := reflect.New(rv.Type())
		ptr.Elem().Set(rv)
		i.scope.Set(name, runtime.Value{
			Type:          rv.Type(),
			Value:         ptr.Elem(),
			IsAddressable: true,
		})
		// 注册类型名
		i.typeNames[rv.Type()] = name
	}
}

// BindFunc 绑定一个函数到全局作用域
// 示例: inter.BindFunc("add", func(a, b int) int { return a + b })
func (i *Interpreter) BindFunc(name string, fn interface{}) {
	rv := reflect.ValueOf(fn)
	if rv.Kind() != reflect.Func {
		panic("BindFunc: argument must be a function")
	}
	i.scope.Set(name, runtime.Value{
		Type:  rv.Type(),
		Value: rv,
	})
}

// RegisterPackage 注册一个包到解释器
// 用法: inter.RegisterPackage("github.com/gin-gonic/gin", ginPkg)
func (i *Interpreter) RegisterPackage(path string, pkg *runtime.Package) {
	i.env.Packages.Register(path, pkg)
}

// NewPackage 创建一个新的空包
// 用法: pkg := inter.NewPackage("gin")
func (i *Interpreter) NewPackage(name string) *runtime.Package {
	return runtime.NewPackage(name)
}

// RegisterPackageFromStruct 从结构体实例自动注册包
// 会将结构体的导出方法注册为包函数
// 用法:
//
//	type MyAPI struct{}
//	func (m *MyAPI) Hello() string { return "hello" }
//	inter.RegisterPackageFromStruct("myapi", &MyAPI{})
func (i *Interpreter) RegisterPackageFromStruct(path string, obj interface{}) {
	rv := reflect.ValueOf(obj)
	rt := rv.Type()

	// 获取包名（路径的最后一部分）
	parts := strings.Split(path, "/")
	pkgName := parts[len(parts)-1]

	pkg := runtime.NewPackage(pkgName)

	// 注册所有导出的方法
	for j := 0; j < rt.NumMethod(); j++ {
		method := rt.Method(j)
		if method.IsExported() {
			// 绑定方法到对象
			pkg.Functions[method.Name] = rv.Method(j).Interface()
		}
	}

	// 如果是结构体指针，也注册其类型
	if rv.Kind() == reflect.Ptr && rv.Elem().Kind() == reflect.Struct {
		pkg.Types[rv.Elem().Type().Name()] = rv.Elem().Type()
	}

	i.env.Packages.Register(path, pkg)
}

// RegisterType 注册一个类型到指定包
// 用法: inter.RegisterType("github.com/gin-gonic/gin", "Engine", reflect.TypeOf(gin.Engine{}))
func (i *Interpreter) RegisterType(pkgPath string, typeName string, t reflect.Type) {
	pkg, err := i.env.Packages.Get(pkgPath)
	if err != nil {
		// 包不存在，创建新包
		parts := strings.Split(pkgPath, "/")
		pkgName := parts[len(parts)-1]
		pkg = runtime.NewPackage(pkgName)
		i.env.Packages.Register(pkgPath, pkg)
	}
	pkg.Types[typeName] = t
	// 同时注册类型名映射
	i.typeNames[t] = typeName
}

// RegisterFunc 注册一个函数到指定包
// 用法: inter.RegisterFunc("github.com/gin-gonic/gin", "Default", gin.Default)
func (i *Interpreter) RegisterFunc(pkgPath string, funcName string, fn interface{}) {
	pkg, err := i.env.Packages.Get(pkgPath)
	if err != nil {
		// 包不存在，创建新包
		parts := strings.Split(pkgPath, "/")
		pkgName := parts[len(parts)-1]
		pkg = runtime.NewPackage(pkgName)
		i.env.Packages.Register(pkgPath, pkg)
	}
	pkg.Functions[funcName] = fn
}

// RegisterVar 注册一个变量到指定包
func (i *Interpreter) RegisterVar(pkgPath string, varName string, v interface{}) {
	pkg, err := i.env.Packages.Get(pkgPath)
	if err != nil {
		parts := strings.Split(pkgPath, "/")
		pkgName := parts[len(parts)-1]
		pkg = runtime.NewPackage(pkgName)
		i.env.Packages.Register(pkgPath, pkg)
	}
	pkg.Variables[varName] = v
}

// RegisterConst 注册一个常量到指定包
func (i *Interpreter) RegisterConst(pkgPath string, constName string, c interface{}) {
	pkg, err := i.env.Packages.Get(pkgPath)
	if err != nil {
		parts := strings.Split(pkgPath, "/")
		pkgName := parts[len(parts)-1]
		pkg = runtime.NewPackage(pkgName)
		i.env.Packages.Register(pkgPath, pkg)
	}
	pkg.Constants[constName] = c
}

// execDecl 执行声明
func (i *Interpreter) execDecl(decl ast.Decl) error {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		return i.execFuncDecl(d)
	case *ast.GenDecl:
		return i.execGenDecl(d)
	default:
		return fmt.Errorf("unsupported declaration type: %T", decl)
	}
}

// execGenDecl 执行通用声明（变量、常量、类型）
func (i *Interpreter) execGenDecl(decl *ast.GenDecl) error {
	for _, spec := range decl.Specs {
		switch s := spec.(type) {
		case *ast.ValueSpec:
			// 变量或常量声明
			if s.Values != nil {
				// 先求值所有右边的表达式
				var values []runtime.Value
				for _, valExpr := range s.Values {
					val, err := i.evalExpr(valExpr)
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

				// 然后赋值给左边的名称
				for idx, name := range s.Names {
					if idx >= len(values) {
						return fmt.Errorf("not enough values to assign")
					}
					i.scope.Set(name.Name, values[idx])
				}
			} else if s.Type != nil {
				// 没有初始值，使用类型的零值（创建可寻址的值）
				t, err := i.resolveType(s.Type)
				if err != nil {
					return err
				}
				for _, name := range s.Names {
					// 创建可寻址的值：使用 reflect.New 创建指针，然后存储 Elem()
					ptr := reflect.New(t)
					val := runtime.Value{
						Type:          t,
						Value:         ptr.Elem(),
						IsAddressable: true,
					}
					i.scope.Set(name.Name, val)
				}
			}

		case *ast.TypeSpec:
			// 类型声明
			if s.Type != nil {
				t, err := i.resolveType(s.Type)
				if err != nil {
					return err
				}
				// 将类型保存到作用域
				i.scope.Set(s.Name.Name, runtime.Value{
					Type:  reflect.TypeOf(t),
					Value: reflect.ValueOf(t),
				})
				// 保存类型名称映射
				i.typeNames[t] = s.Name.Name
			}

		case *ast.ImportSpec:
			// 导入声明
			if s.Path != nil {
				// 解析导入路径
				importPath, err := strconv.Unquote(s.Path.Value)
				if err != nil {
					return err
				}

				// 获取包名
				pkgName := s.Name
				if pkgName == nil {
					// 使用默认包名（路径的最后一部分）
					parts := strings.Split(importPath, "/")
					pkgName = &ast.Ident{Name: parts[len(parts)-1]}
				}

				// 首先尝试从脚本包获取
				if scriptPkg, ok := i.scriptPkgs[importPath]; ok {
					// 将脚本包添加到作用域
					i.scope.Set(pkgName.Name, runtime.Value{
						Type:  reflect.TypeOf(scriptPkg),
						Value: reflect.ValueOf(scriptPkg),
					})
					continue
				}

				// 从注册表获取包
				pkg, err := i.env.Packages.Get(importPath)
				if err != nil {
					return err
				}

				// 将包的内容添加到作用域
				// 这里简化处理：直接将包对象存储
				i.scope.Set(pkgName.Name, runtime.Value{
					Type:  reflect.TypeOf(pkg),
					Value: reflect.ValueOf(pkg),
				})
			}
		}
	}

	return nil
}

// execFuncDecl 执行函数声明
func (i *Interpreter) execFuncDecl(decl *ast.FuncDecl) error {
	funcValue := &Function{
		decl:        decl,
		interpreter: i,
		closure:     i.scope,
	}

	// 检查是否是方法声明（有 receiver）
	if decl.Recv != nil && len(decl.Recv.List) > 0 {
		// 获取 receiver 类型名
		recv := decl.Recv.List[0]
		typeName := i.getReceiverTypeName(recv.Type)
		if typeName == "" {
			return fmt.Errorf("invalid receiver type")
		}

		// 获取或创建方法集
		methodSet, ok := i.methods[typeName]
		if !ok {
			methodSet = NewMethodSet()
			i.methods[typeName] = methodSet
		}

		// 添加方法
		methodSet.methods[decl.Name.Name] = funcValue
		return nil
	}

	// 普通函数，保存到作用域
	i.scope.Set(decl.Name.Name, runtime.Value{
		Type:  reflect.TypeOf(funcValue),
		Value: reflect.ValueOf(funcValue),
	})

	return nil
}

// getReceiverTypeName 获取 receiver 的类型名
func (i *Interpreter) getReceiverTypeName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		// 指针类型 *T
		if ident, ok := e.X.(*ast.Ident); ok {
			return ident.Name
		}
	}
	return ""
}

// Function 表示一个函数
type Function struct {
	decl        *ast.FuncDecl
	interpreter *Interpreter
	closure     *runtime.Scope
}

// Call 调用函数
func (f *Function) Call(args []runtime.Value) ([]runtime.Value, error) {
	// 创建新作用域
	funcScope := runtime.NewScope(f.closure)

	// 绑定参数
	if f.decl.Type.Params != nil {
		paramIdx := 0
		fieldIdx := 0
		fields := f.decl.Type.Params.List

		for fieldIdx < len(fields) {
			field := fields[fieldIdx]

			// 检查是否是可变参数
			isVariadic := false
			fieldType := field.Type
			if ellipsis, ok := fieldType.(*ast.Ellipsis); ok {
				isVariadic = true
				fieldType = ellipsis.Elt
			}

			if isVariadic {
				// 可变参数：收集剩余的所有参数到一个切片
				elemType, err := f.interpreter.resolveType(fieldType)
				if err != nil {
					return nil, err
				}

				// 创建切片
				sliceType := reflect.SliceOf(elemType)
				slice := reflect.MakeSlice(sliceType, 0, len(args)-paramIdx)

				// 添加所有剩余参数
				for paramIdx < len(args) {
					arg := args[paramIdx]
					// 确保类型匹配
					if arg.Value.Type().AssignableTo(elemType) {
						slice = reflect.Append(slice, arg.Value)
					} else if arg.Value.Type().ConvertibleTo(elemType) {
						slice = reflect.Append(slice, arg.Value.Convert(elemType))
					} else {
						return nil, fmt.Errorf("cannot convert argument to variadic parameter type")
					}
					paramIdx++
				}

				// 设置可变参数
				for _, name := range field.Names {
					funcScope.Set(name.Name, runtime.Value{
						Type:  sliceType,
						Value: slice,
					})
				}
			} else {
				// 普通参数
				for _, name := range field.Names {
					if paramIdx >= len(args) {
						return nil, fmt.Errorf("not enough arguments")
					}
					funcScope.Set(name.Name, args[paramIdx])
					paramIdx++
				}
			}

			fieldIdx++
		}
	}

	// 保存当前作用域和 defer 栈
	oldScope := f.interpreter.scope
	oldDefers := f.interpreter.defers
	f.interpreter.scope = funcScope
	f.interpreter.defers = nil

	// 确保执行 defer 调用
	defer func() {
		// 按 LIFO 顺序执行 defer
		for i := len(f.interpreter.defers) - 1; i >= 0; i-- {
			_ = f.interpreter.defers[i].fn()
		}
		f.interpreter.defers = oldDefers
		f.interpreter.scope = oldScope
	}()

	// 执行函数体
	result, err := f.interpreter.execBlockStmt(f.decl.Body)
	if err != nil {
		if retErr, ok := err.(*ReturnError); ok {
			return retErr.Values, nil
		}
		return nil, err
	}

	return result, nil
}

// CallWithReceiver 调用方法（带 receiver）
func (f *Function) CallWithReceiver(args []runtime.Value) ([]runtime.Value, error) {
	// 创建新作用域
	funcScope := runtime.NewScope(f.closure)

	// 绑定 receiver
	if f.decl.Recv != nil && len(f.decl.Recv.List) > 0 {
		recv := f.decl.Recv.List[0]
		if len(recv.Names) > 0 && len(args) > 0 {
			funcScope.Set(recv.Names[0].Name, args[0])
		}
		// 移除 receiver，剩下的是普通参数
		args = args[1:]
	}

	// 绑定参数
	if f.decl.Type.Params != nil {
		paramIdx := 0
		fieldIdx := 0
		fields := f.decl.Type.Params.List

		for fieldIdx < len(fields) {
			field := fields[fieldIdx]

			// 检查是否是可变参数
			isVariadic := false
			fieldType := field.Type
			if ellipsis, ok := fieldType.(*ast.Ellipsis); ok {
				isVariadic = true
				fieldType = ellipsis.Elt
			}

			if isVariadic {
				// 可变参数：收集剩余的所有参数到一个切片
				elemType, err := f.interpreter.resolveType(fieldType)
				if err != nil {
					return nil, err
				}

				// 创建切片
				sliceType := reflect.SliceOf(elemType)
				slice := reflect.MakeSlice(sliceType, 0, len(args)-paramIdx)

				// 添加所有剩余参数
				for paramIdx < len(args) {
					arg := args[paramIdx]
					if arg.Value.Type().AssignableTo(elemType) {
						slice = reflect.Append(slice, arg.Value)
					} else if arg.Value.Type().ConvertibleTo(elemType) {
						slice = reflect.Append(slice, arg.Value.Convert(elemType))
					} else {
						return nil, fmt.Errorf("cannot convert argument to variadic parameter type")
					}
					paramIdx++
				}

				for _, name := range field.Names {
					funcScope.Set(name.Name, runtime.Value{
						Type:  sliceType,
						Value: slice,
					})
				}
			} else {
				// 普通参数
				for _, name := range field.Names {
					if paramIdx >= len(args) {
						return nil, fmt.Errorf("not enough arguments")
					}
					funcScope.Set(name.Name, args[paramIdx])
					paramIdx++
				}
			}

			fieldIdx++
		}
	}

	// 保存当前作用域和 defer 栈
	oldScope := f.interpreter.scope
	oldDefers := f.interpreter.defers
	f.interpreter.scope = funcScope
	f.interpreter.defers = nil

	// 确保执行 defer 调用
	defer func() {
		for i := len(f.interpreter.defers) - 1; i >= 0; i-- {
			_ = f.interpreter.defers[i].fn()
		}
		f.interpreter.defers = oldDefers
		f.interpreter.scope = oldScope
	}()

	// 执行函数体
	result, err := f.interpreter.execBlockStmt(f.decl.Body)
	if err != nil {
		if retErr, ok := err.(*ReturnError); ok {
			return retErr.Values, nil
		}
		return nil, err
	}

	return result, nil
}

// CallWithTypeArgs 调用泛型函数（带类型参数）
func (f *Function) CallWithTypeArgs(args []runtime.Value, typeArgs []reflect.Type) ([]runtime.Value, error) {
	// 创建新作用域
	funcScope := runtime.NewScope(f.closure)

	// 绑定类型参数到作用域
	if f.decl.Type.TypeParams != nil {
		typeParamIdx := 0
		for _, typeParam := range f.decl.Type.TypeParams.List {
			for _, name := range typeParam.Names {
				if typeParamIdx < len(typeArgs) {
					funcScope.Set(name.Name, runtime.Value{
						Type:  reflect.TypeOf(typeArgs[typeParamIdx]),
						Value: reflect.ValueOf(typeArgs[typeParamIdx]),
					})
					typeParamIdx++
				}
			}
		}
	}

	// 绑定参数
	if f.decl.Type.Params != nil {
		paramIdx := 0
		for _, field := range f.decl.Type.Params.List {
			for _, name := range field.Names {
				if paramIdx >= len(args) {
					return nil, fmt.Errorf("not enough arguments")
				}
				funcScope.Set(name.Name, args[paramIdx])
				paramIdx++
			}
		}
	}

	// 保存当前作用域和 defer 栈
	oldScope := f.interpreter.scope
	oldDefers := f.interpreter.defers
	f.interpreter.scope = funcScope
	f.interpreter.defers = nil

	// 确保执行 defer 调用
	defer func() {
		for i := len(f.interpreter.defers) - 1; i >= 0; i-- {
			_ = f.interpreter.defers[i].fn()
		}
		f.interpreter.defers = oldDefers
		f.interpreter.scope = oldScope
	}()

	// 执行函数体
	result, err := f.interpreter.execBlockStmt(f.decl.Body)
	if err != nil {
		if retErr, ok := err.(*ReturnError); ok {
			return retErr.Values, nil
		}
		return nil, err
	}

	return result, nil
}

// ReturnError 表示 return 语句
type ReturnError struct {
	Values []runtime.Value
}

func (r *ReturnError) Error() string {
	return "return"
}

// GetEnvironment 获取环境
func (i *Interpreter) GetEnvironment() *runtime.Environment {
	return i.env
}

// GetTypeName 获取类型的名称
func (i *Interpreter) GetTypeName(t reflect.Type) string {
	// 首先检查是否是已注册的类型
	if name, ok := i.typeNames[t]; ok {
		return name
	}
	// 否则使用反射的类型名
	return t.Name()
}

// LoadPackage 加载脚本包
func (i *Interpreter) LoadPackage(code string, pkgPath string) error {
	_, err := i.EvalWithPath(code, pkgPath)
	return err
}

// GetScriptPackage 获取脚本包
func (i *Interpreter) GetScriptPackage(path string) (*ScriptPackage, bool) {
	pkg, ok := i.scriptPkgs[path]
	return pkg, ok
}
