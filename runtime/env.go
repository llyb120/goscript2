package runtime

import (
	"fmt"
	"reflect"
	"sync"
)

// Value 表示运行时的值
type Value struct {
	Type  reflect.Type
	Value reflect.Value
	// IsAddressable 表示这个值是否可寻址（即是否存储在堆上）
	IsAddressable bool
}

// Scope 表示一个作用域
type Scope struct {
	parent    *Scope
	variables map[string]Value
	mu        sync.RWMutex
}

// NewScope 创建新的作用域
func NewScope(parent *Scope) *Scope {
	return &Scope{
		parent:    parent,
		variables: make(map[string]Value),
	}
}

// Set 设置变量
func (s *Scope) Set(name string, value Value) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.variables[name] = value
}

// Get 获取变量
func (s *Scope) Get(name string) (Value, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if val, ok := s.variables[name]; ok {
		return val, true
	}

	if s.parent != nil {
		return s.parent.Get(name)
	}

	return Value{}, false
}

// Update 更新变量（向上查找）
func (s *Scope) Update(name string, value Value) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.variables[name]; ok {
		s.variables[name] = value
		return nil
	}

	if s.parent != nil {
		return s.parent.Update(name, value)
	}

	return fmt.Errorf("undefined variable: %s", name)
}

// ForEach 遍历当前作用域的所有变量
func (s *Scope) ForEach(fn func(name string, value Value)) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for name, value := range s.variables {
		fn(name, value)
	}
}

// Environment 表示运行时环境
type Environment struct {
	GlobalScope *Scope
	Packages    *PackageRegistry
	TypeCache   *TypeCache
}

// NewEnvironment 创建新环境
func NewEnvironment() *Environment {
	env := &Environment{
		GlobalScope: NewScope(nil),
		Packages:    NewPackageRegistry(),
		TypeCache:   NewTypeCache(),
	}

	// 注册内置类型和函数
	env.registerBuiltins()

	return env
}

// registerBuiltins 注册内置函数和类型
func (e *Environment) registerBuiltins() {
	// 内置函数
	builtins := map[string]interface{}{
		"len":     builtinLen,
		"cap":     builtinCap,
		"append":  builtinAppend,
		"copy":    builtinCopy,
		"delete":  builtinDelete,
		"panic":   builtinPanic,
		"recover": builtinRecover,
		"make":    builtinMake,
		"new":     builtinNew,
		"close":   builtinClose,
		"print":   builtinPrint,
		"println": builtinPrintln,
	}

	for name, fn := range builtins {
		e.GlobalScope.Set(name, Value{
			Type:  reflect.TypeOf(fn),
			Value: reflect.ValueOf(fn),
		})
	}
}

// 内置函数实现
func builtinLen(v interface{}) int {
	rv := reflect.ValueOf(v)
	return rv.Len()
}

func builtinCap(v interface{}) int {
	rv := reflect.ValueOf(v)
	return rv.Cap()
}

func builtinAppend(slice interface{}, elems ...interface{}) interface{} {
	rv := reflect.ValueOf(slice)
	for _, elem := range elems {
		rv = reflect.Append(rv, reflect.ValueOf(elem))
	}
	return rv.Interface()
}

func builtinCopy(dst, src interface{}) int {
	return reflect.Copy(reflect.ValueOf(dst), reflect.ValueOf(src))
}

func builtinDelete(m interface{}, key interface{}) {
	reflect.ValueOf(m).SetMapIndex(reflect.ValueOf(key), reflect.Value{})
}

func builtinPanic(v interface{}) {
	panic(v)
}

func builtinRecover() interface{} {
	return recover()
}

func builtinMake(t reflect.Type, args ...int) interface{} {
	switch t.Kind() {
	case reflect.Slice:
		if len(args) == 1 {
			return reflect.MakeSlice(t, args[0], args[0]).Interface()
		} else if len(args) == 2 {
			return reflect.MakeSlice(t, args[0], args[1]).Interface()
		}
	case reflect.Map:
		return reflect.MakeMap(t).Interface()
	case reflect.Chan:
		if len(args) == 0 {
			return reflect.MakeChan(t, 0).Interface()
		}
		return reflect.MakeChan(t, args[0]).Interface()
	}
	return nil
}

func builtinNew(t reflect.Type) interface{} {
	return reflect.New(t).Interface()
}

func builtinClose(ch interface{}) {
	reflect.ValueOf(ch).Close()
}

func builtinPrint(args ...interface{}) {
	fmt.Print(args...)
}

func builtinPrintln(args ...interface{}) {
	fmt.Println(args...)
}
