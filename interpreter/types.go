package interpreter

import (
	"fmt"
	"go/ast"
	"reflect"

	"github.com/llyb120/goscript2/runtime"
)

// resolveType 解析类型表达式
func (i *Interpreter) resolveType(expr ast.Expr) (reflect.Type, error) {
	switch e := expr.(type) {
	case *ast.Ident:
		return i.resolveBasicType(e.Name)

	case *ast.ArrayType:
		elemType, err := i.resolveType(e.Elt)
		if err != nil {
			return nil, err
		}
		if e.Len == nil {
			// 切片
			return reflect.SliceOf(elemType), nil
		}
		// 数组
		length, err := i.evalExpr(e.Len)
		if err != nil {
			return nil, err
		}
		return reflect.ArrayOf(int(length.Value.Int()), elemType), nil

	case *ast.MapType:
		keyType, err := i.resolveType(e.Key)
		if err != nil {
			return nil, err
		}
		valueType, err := i.resolveType(e.Value)
		if err != nil {
			return nil, err
		}
		return reflect.MapOf(keyType, valueType), nil

	case *ast.ChanType:
		elemType, err := i.resolveType(e.Value)
		if err != nil {
			return nil, err
		}
		// 确定channel方向
		var dir reflect.ChanDir
		switch e.Dir {
		case ast.SEND:
			dir = reflect.SendDir
		case ast.RECV:
			dir = reflect.RecvDir
		default:
			dir = reflect.BothDir
		}
		return reflect.ChanOf(dir, elemType), nil

	case *ast.StarExpr:
		elemType, err := i.resolveType(e.X)
		if err != nil {
			return nil, err
		}
		return reflect.PtrTo(elemType), nil

	case *ast.StructType:
		return i.resolveStructType(e)

	case *ast.InterfaceType:
		// 简化处理：返回 interface{}
		return reflect.TypeOf((*interface{})(nil)).Elem(), nil

	case *ast.FuncType:
		return i.resolveFuncType(e)

	case *ast.SelectorExpr:
		// 包.类型
		if ident, ok := e.X.(*ast.Ident); ok {
			// 首先从作用域查找包（通过 import 导入的）
			if pkgVal, ok := i.scope.Get(ident.Name); ok {
				// 检查是否是原生包
				if pkg, ok := pkgVal.Value.Interface().(*runtime.Package); ok {
					if t, ok := pkg.Types[e.Sel.Name]; ok {
						return t, nil
					}
					return nil, fmt.Errorf("type not found: %s.%s", ident.Name, e.Sel.Name)
				}
				// 检查是否是脚本包
				if scriptPkg, ok := pkgVal.Value.Interface().(*ScriptPackage); ok {
					if t, ok := scriptPkg.Types[e.Sel.Name]; ok {
						return t, nil
					}
					return nil, fmt.Errorf("type not found: %s.%s", ident.Name, e.Sel.Name)
				}
			}
			// 回退到直接从注册表查找（用于未 import 的情况）
			pkg, err := i.env.Packages.Get(ident.Name)
			if err != nil {
				return nil, fmt.Errorf("package not found: %s", ident.Name)
			}
			if t, ok := pkg.Types[e.Sel.Name]; ok {
				return t, nil
			}
			return nil, fmt.Errorf("type not found: %s.%s", ident.Name, e.Sel.Name)
		}
	}

	return nil, fmt.Errorf("unsupported type expression: %T", expr)
}

// resolveBasicType 解析基本类型
func (i *Interpreter) resolveBasicType(name string) (reflect.Type, error) {
	switch name {
	case "int":
		return reflect.TypeOf(int(0)), nil
	case "int8":
		return reflect.TypeOf(int8(0)), nil
	case "int16":
		return reflect.TypeOf(int16(0)), nil
	case "int32":
		return reflect.TypeOf(int32(0)), nil
	case "int64":
		return reflect.TypeOf(int64(0)), nil
	case "uint":
		return reflect.TypeOf(uint(0)), nil
	case "uint8":
		return reflect.TypeOf(uint8(0)), nil
	case "uint16":
		return reflect.TypeOf(uint16(0)), nil
	case "uint32":
		return reflect.TypeOf(uint32(0)), nil
	case "uint64":
		return reflect.TypeOf(uint64(0)), nil
	case "float32":
		return reflect.TypeOf(float32(0)), nil
	case "float64":
		return reflect.TypeOf(float64(0)), nil
	case "complex64":
		return reflect.TypeOf(complex64(0)), nil
	case "complex128":
		return reflect.TypeOf(complex128(0)), nil
	case "string":
		return reflect.TypeOf(""), nil
	case "bool":
		return reflect.TypeOf(false), nil
	case "byte":
		return reflect.TypeOf(byte(0)), nil
	case "rune":
		return reflect.TypeOf(rune(0)), nil
	case "any":
		return reflect.TypeOf((*interface{})(nil)).Elem(), nil
	case "error":
		return reflect.TypeOf((*error)(nil)).Elem(), nil
	case "uintptr":
		return reflect.TypeOf(uintptr(0)), nil
	default:
		// 尝试从作用域获取自定义类型
		if val, ok := i.scope.Get(name); ok {
			if t, ok := val.Value.Interface().(reflect.Type); ok {
				return t, nil
			}
		}
		return nil, fmt.Errorf("unknown type: %s", name)
	}
}

// resolveStructType 解析结构体类型
func (i *Interpreter) resolveStructType(expr *ast.StructType) (reflect.Type, error) {
	var fields []reflect.StructField

	for _, field := range expr.Fields.List {
		fieldType, err := i.resolveType(field.Type)
		if err != nil {
			return nil, err
		}

		// 解析 tag
		var tag reflect.StructTag
		if field.Tag != nil {
			// 去掉引号
			tagStr := field.Tag.Value
			if len(tagStr) >= 2 {
				// 移除反引号
				tag = reflect.StructTag(tagStr[1 : len(tagStr)-1])
			}
		}

		if len(field.Names) == 0 {
			// 匿名字段
			fields = append(fields, reflect.StructField{
				Name:      fieldType.Name(),
				Type:      fieldType,
				Anonymous: true,
				Tag:       tag,
			})
		} else {
			for _, name := range field.Names {
				fields = append(fields, reflect.StructField{
					Name: name.Name,
					Type: fieldType,
					Tag:  tag,
				})
			}
		}
	}

	return reflect.StructOf(fields), nil
}

// resolveFuncType 解析函数类型
func (i *Interpreter) resolveFuncType(expr *ast.FuncType) (reflect.Type, error) {
	// 解析参数类型
	var inTypes []reflect.Type
	if expr.Params != nil {
		for _, field := range expr.Params.List {
			paramType, err := i.resolveType(field.Type)
			if err != nil {
				return nil, err
			}
			if len(field.Names) == 0 {
				inTypes = append(inTypes, paramType)
			} else {
				for range field.Names {
					inTypes = append(inTypes, paramType)
				}
			}
		}
	}

	// 解析返回值类型
	var outTypes []reflect.Type
	if expr.Results != nil {
		for _, field := range expr.Results.List {
			resultType, err := i.resolveType(field.Type)
			if err != nil {
				return nil, err
			}
			if len(field.Names) == 0 {
				outTypes = append(outTypes, resultType)
			} else {
				for range field.Names {
					outTypes = append(outTypes, resultType)
				}
			}
		}
	}

	return reflect.FuncOf(inTypes, outTypes, false), nil
}
