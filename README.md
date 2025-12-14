# github.com/llyb120/goscript2 - Go 解释器

一个用 Go 实现的 Go 语言解释器，支持 Go 语言的主要特性。

## 特性

- ✅ 使用 Go 自带的 AST 进行编译和解释
- ✅ 支持 Go 语言的所有基本语法
- ✅ 函数和结构体使用反射调用
- ✅ 反射缓存优化性能
- ✅ 支持 Goroutine 和 Channel
- ✅ 支持包注册系统（动态 import）
- ✅ 支持类型断言和类型转换
- ✅ 完整的测试用例

## 项目结构

```
github.com/llyb120/goscript2/
├── runtime/           # 运行时环境
│   ├── env.go        # 环境和作用域管理
│   ├── typecache.go  # 反射类型缓存
│   └── package.go    # 包注册系统
├── interpreter/       # 解释器核心
│   ├── interpreter.go # 主解释器
│   ├── expr.go       # 表达式求值
│   ├── stmt.go       # 语句执行
│   ├── call.go       # 函数调用
│   ├── types.go      # 类型解析
│   └── interpreter_test.go # 测试用例
├── examples/          # 示例程序
│   ├── basic/        # 基础示例
│   ├── goroutine/    # 并发示例
│   └── reflection/   # 反射示例
├── main.go           # 主入口
├── go.mod
└── README.md
```

## 安装

```bash
git clone https://github.com/yourusername/github.com/llyb120/goscript2.git
cd github.com/llyb120/goscript2
go mod tidy
```

## 使用

### 基本使用

```go
package main

import (
    "fmt"
    "github.com/llyb120/goscript2/interpreter"
)

func main() {
    // 创建解释器
    interp := interpreter.New()
    
    // 执行代码
    code := `
        package main
        
        func fibonacci(n int) int {
            if n <= 1 {
                return n
            }
            return fibonacci(n-1) + fibonacci(n-2)
        }
        
        var result = fibonacci(10)
    `
    
    _, err := interp.Eval(code)
    if err != nil {
        fmt.Printf("错误: %v\n", err)
        return
    }
    
    // 获取结果
    result, _ := interp.EvalExpr("result")
    fmt.Printf("斐波那契数列第10项: %v\n", result)
}
```

### 表达式求值

```go
interp := interpreter.New()

// 算术表达式
result, _ := interp.EvalExpr("10 + 20 * 3")
fmt.Println(result) // 70

// 字符串操作
result, _ = interp.EvalExpr(`"Hello" + " " + "World"`)
fmt.Println(result) // "Hello World"

// 布尔表达式
result, _ = interp.EvalExpr("5 > 3 && 10 < 20")
fmt.Println(result) // true
```

### 注册自定义包

```go
package main

import (
    "github.com/llyb120/goscript2/interpreter"
    "github.com/llyb120/goscript2/runtime"
    "reflect"
)

type MyStruct struct {
    Value int
}

func (m MyStruct) GetValue() int {
    return m.Value
}

func main() {
    interp := interpreter.New()
    
    // 创建自定义包
    pkg := runtime.NewPackage("mypkg")
    
    // 注册类型
    pkg.AddType("MyStruct", reflect.TypeOf(MyStruct{}))
    
    // 注册函数
    pkg.AddFunction("NewMyStruct", func(v int) MyStruct {
        return MyStruct{Value: v}
    })
    
    // 注册包
    interp.GetEnvironment().Packages.Register("mypkg", pkg)
    
    // 使用自定义包
    code := `
        package main
        import "mypkg"
        
        var s = mypkg.NewMyStruct(42)
        var value = s.GetValue()
    `
    
    interp.Eval(code)
}
```

## 运行示例

### 基础示例

```bash
go run examples/basic/main.go
```

### Goroutine 示例

```bash
go run examples/goroutine/main.go
```

### 反射示例

```bash
go run examples/reflection/main.go
```

## 运行测试

```bash
# 运行所有测试
go test ./...

# 运行特定测试
go test ./interpreter -v

# 运行单个测试
go test ./interpreter -run TestBasicArithmetic -v
```

## 支持的语法

### 基本类型

- ✅ 整数类型: int, int8, int16, int32, int64
- ✅ 无符号整数: uint, uint8, uint16, uint32, uint64
- ✅ 浮点数: float32, float64
- ✅ 复数: complex64, complex128
- ✅ 字符串: string
- ✅ 布尔: bool
- ✅ 字节和符文: byte, rune

### 复合类型

- ✅ 数组: [N]T
- ✅ 切片: []T
- ✅ Map: map[K]V
- ✅ 结构体: struct
- ✅ 指针: *T
- ✅ 函数: func
- ✅ 接口: interface
- ✅ Channel: chan T

### 运算符

- ✅ 算术: +, -, *, /, %
- ✅ 比较: ==, !=, <, >, <=, >=
- ✅ 逻辑: &&, ||, !
- ✅ 位运算: &, |, ^, <<, >>
- ✅ 自增自减: ++, --
- ✅ 赋值: =, :=, +=, -=, *=, /=, %=

### 控制流

- ✅ if/else
- ✅ for 循环
- ✅ range 循环
- ✅ switch
- ✅ break/continue
- ✅ return

### 函数

- ✅ 函数声明
- ✅ 函数调用
- ✅ 多返回值
- ✅ 可变参数
- ✅ 闭包
- ✅ 匿名函数
- ✅ 递归

### 并发

- ✅ Goroutine (go 语句)
- ✅ Channel 创建和操作
- ✅ Channel 发送和接收
- ✅ Channel 关闭
- ✅ range over channel

### 高级特性

- ✅ 方法调用
- ✅ 接口
- ✅ 类型断言
- ✅ 类型转换
- ✅ 指针操作
- ✅ 反射
- ✅ 包导入

## 性能优化

### 反射缓存

解释器使用反射缓存来优化性能：

```go
type TypeCache struct {
    types   map[string]*CachedType
    mu      sync.RWMutex
}

type CachedType struct {
    Type    reflect.Type
    Methods map[string]*CachedMethod
    Fields  map[string]int
}
```

每个类型只进行一次反射，后续调用直接使用缓存的信息。

### 作用域管理

使用高效的作用域链实现变量查找：

```go
type Scope struct {
    parent    *Scope
    variables map[string]Value
    mu        sync.RWMutex
}
```

## 限制

由于 Go 语言的限制，有以下已知限制：

1. **动态 import**: Go 无法真正动态导入包，所以需要提前在代码中注册包
2. **defer**: 尚未完全实现 defer 语句
3. **select**: select 语句支持有限
4. **goto**: 不支持 goto 语句
5. **类型系统**: 某些复杂的类型操作可能不完全支持

## 测试覆盖

项目包含完整的测试用例，涵盖：

- ✅ 基本算术运算
- ✅ 字符串操作
- ✅ 布尔运算
- ✅ 变量声明
- ✅ 函数定义和调用
- ✅ 控制流（if, for, switch）
- ✅ 数据结构（slice, map, struct）
- ✅ 指针操作
- ✅ 类型断言
- ✅ 递归函数
- ✅ 闭包
- ✅ Channel 操作
- ✅ Goroutine
- ✅ 反射和方法调用
- ✅ 包导入
- ✅ 多返回值
- ✅ 可变参数

运行测试：

```bash
go test ./interpreter -v -cover
```

## 贡献

欢迎提交 Issue 和 Pull Request！

## 许可证

MIT License

## 作者

github.com/llyb120/goscript2 开发团队

## 致谢

本项目使用了 Go 标准库的 AST 解析器和反射功能。

