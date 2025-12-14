package runtime

import (
	"reflect"
	"sync"
)

// TypeCache 缓存反射类型信息，避免重复反射
type TypeCache struct {
	types map[string]*CachedType
	mu    sync.RWMutex
}

// CachedType 缓存的类型信息
type CachedType struct {
	Type    reflect.Type
	Methods map[string]*CachedMethod
	Fields  map[string]int // 字段名到索引的映射
}

// CachedMethod 缓存的方法信息
type CachedMethod struct {
	Index      int
	Method     reflect.Method
	NumIn      int
	NumOut     int
	IsVariadic bool
}

// NewTypeCache 创建类型缓存
func NewTypeCache() *TypeCache {
	return &TypeCache{
		types: make(map[string]*CachedType),
	}
}

// Get 获取缓存的类型
func (tc *TypeCache) Get(t reflect.Type) *CachedType {
	key := t.String()

	tc.mu.RLock()
	cached, ok := tc.types[key]
	tc.mu.RUnlock()

	if ok {
		return cached
	}

	// 缓存不存在，创建新的
	tc.mu.Lock()
	defer tc.mu.Unlock()

	// 双重检查
	if cached, ok := tc.types[key]; ok {
		return cached
	}

	cached = &CachedType{
		Type:    t,
		Methods: make(map[string]*CachedMethod),
		Fields:  make(map[string]int),
	}

	// 缓存方法
	for i := 0; i < t.NumMethod(); i++ {
		method := t.Method(i)
		cached.Methods[method.Name] = &CachedMethod{
			Index:      i,
			Method:     method,
			NumIn:      method.Type.NumIn(),
			NumOut:     method.Type.NumOut(),
			IsVariadic: method.Type.IsVariadic(),
		}
	}

	// 缓存字段（如果是结构体）
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			cached.Fields[field.Name] = i
		}
	}

	tc.types[key] = cached
	return cached
}

// GetMethod 获取方法
func (ct *CachedType) GetMethod(name string) (*CachedMethod, bool) {
	method, ok := ct.Methods[name]
	return method, ok
}

// GetField 获取字段索引
func (ct *CachedType) GetField(name string) (int, bool) {
	idx, ok := ct.Fields[name]
	return idx, ok
}
