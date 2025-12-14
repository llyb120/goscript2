package interpreter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestBasicArithmetic 测试基本算术运算
func TestBasicArithmetic(t *testing.T) {
	interp := New()

	tests := []struct {
		name     string
		expr     string
		expected interface{}
	}{
		{"Addition", "1 + 2", 3},
		{"Subtraction", "5 - 3", 2},
		{"Multiplication", "4 * 5", 20},
		{"Division", "10 / 2", 5},
		{"Modulo", "10 % 3", 1},
		{"Complex Expression", "(2 + 3) * 4", 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := interp.EvalExpr(tt.expr)
			if err != nil {
				t.Fatalf("Error evaluating %s: %v", tt.expr, err)
			}
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestStringOperations 测试字符串操作
func TestStringOperations(t *testing.T) {
	interp := New()

	tests := []struct {
		name     string
		expr     string
		expected interface{}
	}{
		{"String Concatenation", `"Hello" + " " + "World"`, "Hello World"},
		{"String Comparison", `"abc" < "xyz"`, true},
		{"String Equality", `"test" == "test"`, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := interp.EvalExpr(tt.expr)
			if err != nil {
				t.Fatalf("Error evaluating %s: %v", tt.expr, err)
			}
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestBooleanOperations 测试布尔运算
func TestBooleanOperations(t *testing.T) {
	interp := New()

	tests := []struct {
		name     string
		expr     string
		expected interface{}
	}{
		{"AND Operation", "true && false", false},
		{"OR Operation", "true || false", true},
		{"NOT Operation", "!true", false},
		{"Comparison", "5 > 3", true},
		{"Equal", "10 == 10", true},
		{"Not Equal", "5 != 3", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := interp.EvalExpr(tt.expr)
			if err != nil {
				t.Fatalf("Error evaluating %s: %v", tt.expr, err)
			}
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestVariableDeclaration 测试变量声明
func TestVariableDeclaration(t *testing.T) {
	interp := New()

	code := `
		package main
		var x = 10
		var y = 20
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查变量值
	result, err := interp.EvalExpr("x + y")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 30 {
		t.Errorf("Expected 30, got %v", result)
	}
}

// TestFunctionDeclaration 测试函数声明
func TestFunctionDeclaration(t *testing.T) {
	interp := New()

	code := `
		package main
		
		func add(a int, b int) int {
			return a + b
		}
		
		var result = add(5, 3)
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查结果
	result, err := interp.EvalExpr("result")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 8 {
		t.Errorf("Expected 8, got %v", result)
	}
}

// TestIfStatement 测试 if 语句
func TestIfStatement(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var result int
		var x = 10
		
		func test() {
			if x > 5 {
				result = 1
			} else {
				result = 0
			}
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 调用函数
	_, err = interp.EvalExpr("test()")
	if err != nil {
		t.Fatalf("Error calling test(): %v", err)
	}

	// 检查结果
	result, err := interp.EvalExpr("result")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 1 {
		t.Errorf("Expected 1, got %v", result)
	}
}

// TestForLoop 测试 for 循环
func TestForLoop(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var sum int
		
		func calculate() {
			sum = 0
			for i := 1; i <= 10; i++ {
				sum = sum + i
			}
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 调用函数
	_, err = interp.EvalExpr("calculate()")
	if err != nil {
		t.Fatalf("Error calling calculate(): %v", err)
	}

	// 检查结果
	result, err := interp.EvalExpr("sum")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 55 {
		t.Errorf("Expected 55, got %v", result)
	}
}

// TestSliceOperations 测试切片操作
func TestSliceOperations(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var numbers = []int{1, 2, 3, 4, 5}
		var length = len(numbers)
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查长度
	result, err := interp.EvalExpr("length")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 5 {
		t.Errorf("Expected 5, got %v", result)
	}
}

// TestMapOperations 测试 Map 操作
func TestMapOperations(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var ages = map[string]int{
			"Alice": 25,
			"Bob": 30,
		}
		var aliceAge = ages["Alice"]
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查值
	result, err := interp.EvalExpr("aliceAge")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 25 {
		t.Errorf("Expected 25, got %v", result)
	}
}

// TestStructOperations 测试结构体操作
func TestStructOperations(t *testing.T) {
	interp := New()

	code := `
		package main
		
		type Person struct {
			Name string
			Age  int
		}
		
		var p = Person{Name: "Alice", Age: 25}
		var name = p.Name
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查值
	result, err := interp.EvalExpr("name")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != "Alice" {
		t.Errorf("Expected 'Alice', got %v", result)
	}
}

// TestPointerOperations 测试指针操作
func TestPointerOperations(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var x = 10
		var p = &x
		var y = *p
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查值
	result, err := interp.EvalExpr("y")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 10 {
		t.Errorf("Expected 10, got %v", result)
	}
}

// TestTypeAssertion 测试类型断言
func TestTypeAssertion(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var i interface{} = 42
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 类型断言
	result, err := interp.EvalExpr("i.(int)")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 42 {
		t.Errorf("Expected 42, got %v", result)
	}
}

// TestRecursiveFunction 测试递归函数
func TestRecursiveFunction(t *testing.T) {
	interp := New()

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
		t.Fatalf("Error: %v", err)
	}

	// 检查结果
	result, err := interp.EvalExpr("result")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 55 {
		t.Errorf("Expected 55, got %v", result)
	}
}

// TestClosures 测试闭包
func TestClosures(t *testing.T) {
	interp := New()

	code := `
		package main
		
		func makeCounter() func() int {
			count := 0
			return func() int {
				count++
				return count
			}
		}
		
		var counter = makeCounter()
		var first = counter()
		var second = counter()
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查第一次调用
	first, err := interp.EvalExpr("first")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if first != 1 {
		t.Errorf("Expected 1, got %v", first)
	}

	// 检查第二次调用
	second, err := interp.EvalExpr("second")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if second != 2 {
		t.Errorf("Expected 2, got %v", second)
	}
}

// TestChannelOperations 测试 channel 操作
func TestChannelOperations(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var ch = make(chan int, 1)
		
		func send() {
			ch <- 42
		}
		
		func receive() int {
			return <-ch
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 发送
	_, err = interp.EvalExpr("send()")
	if err != nil {
		t.Fatalf("Error sending: %v", err)
	}

	// 接收
	result, err := interp.EvalExpr("receive()")
	if err != nil {
		t.Fatalf("Error receiving: %v", err)
	}

	if result != 42 {
		t.Errorf("Expected 42, got %v", result)
	}
}

// TestGoroutine 测试 goroutine
func TestGoroutine(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var done = make(chan bool)
		var result int
		
		func background() {
			result = 42
			done <- true
		}
		
		func test() {
			go background()
			<-done
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 调用测试函数
	_, err = interp.EvalExpr("test()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查结果
	result, err := interp.EvalExpr("result")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 42 {
		t.Errorf("Expected 42, got %v", result)
	}
}

// TestReflectionCache 测试反射缓存
func TestReflectionCache(t *testing.T) {
	interp := New()

	// 测试结构体字段访问（这会使用类型缓存）
	code := `
		package main
		
		type MyStruct struct {
			Value int
			Name  string
		}
		
		var s = MyStruct{Value: 100, Name: "test"}
		var v1 = s.Value
		var v2 = s.Name
		
		// 修改字段
		func modify() {
			s.Value = 200
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查第一次访问
	result, err := interp.EvalExpr("v1")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 100 {
		t.Errorf("Expected 100, got %v", result)
	}

	// 检查第二个字段
	name, err := interp.EvalExpr("v2")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if name != "test" {
		t.Errorf("Expected 'test', got %v", name)
	}
}

// TestPackageImport 测试包导入
func TestPackageImport(t *testing.T) {
	interp := New()

	code := `
		package main
		
		import "fmt"
		
		var message = fmt.Sprintf("Hello %s", "World")
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查结果
	result, err := interp.EvalExpr("message")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != "Hello World" {
		t.Errorf("Expected 'Hello World', got %v", result)
	}
}

// TestMultipleReturnValues 测试多返回值
func TestMultipleReturnValues(t *testing.T) {
	interp := New()

	code := `
		package main
		
		func divide(a, b int) (int, int) {
			return a / b, a % b
		}
		
		var quotient, remainder = divide(10, 3)
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查商
	quotient, err := interp.EvalExpr("quotient")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if quotient != 3 {
		t.Errorf("Expected quotient 3, got %v", quotient)
	}

	// 检查余数
	remainder, err := interp.EvalExpr("remainder")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if remainder != 1 {
		t.Errorf("Expected remainder 1, got %v", remainder)
	}
}

// TestVariadicFunction 测试可变参数函数
func TestVariadicFunction(t *testing.T) {
	interp := New()

	code := `
		package main
		
		func sum(numbers ...int) int {
			total := 0
			for _, n := range numbers {
				total = total + n
			}
			return total
		}
		
		var result = sum(1, 2, 3, 4, 5)
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查结果
	result, err := interp.EvalExpr("result")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 15 {
		t.Errorf("Expected 15, got %v", result)
	}
}

// TestDeferStatement 测试 defer 语句
func TestDeferStatement(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var order = ""
		
		func testDefer() {
			order = order + "1"
			defer func() {
				order = order + "3"
			}()
			order = order + "2"
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 调用函数
	_, err = interp.EvalExpr("testDefer()")
	if err != nil {
		t.Fatalf("Error calling testDefer(): %v", err)
	}

	// 检查结果
	result, err := interp.EvalExpr("order")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != "123" {
		t.Errorf("Expected '123', got %v", result)
	}
}

// TestMultipleDefer 测试多个 defer 语句（LIFO 顺序）
func TestMultipleDefer(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var order = ""
		
		func testMultiDefer() {
			defer func() {
				order = order + "1"
			}()
			defer func() {
				order = order + "2"
			}()
			defer func() {
				order = order + "3"
			}()
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 调用函数
	_, err = interp.EvalExpr("testMultiDefer()")
	if err != nil {
		t.Fatalf("Error calling testMultiDefer(): %v", err)
	}

	// 检查结果（LIFO 顺序: 3, 2, 1）
	result, err := interp.EvalExpr("order")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != "321" {
		t.Errorf("Expected '321', got %v", result)
	}
}

// TestTypeSwitchStatement 测试类型 switch 语句
func TestTypeSwitchStatement(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var result string
		
		func checkType(val interface{}) {
			switch val.(type) {
			case int:
				result = "int"
			case string:
				result = "string"
			case bool:
				result = "bool"
			default:
				result = "unknown"
			}
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 测试 int
	code2 := `
		package main
		var intVal interface{} = 42
	`
	_, err = interp.Eval(code2)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	_, err = interp.EvalExpr("checkType(intVal)")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	result, err := interp.EvalExpr("result")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != "int" {
		t.Errorf("Expected 'int', got %v", result)
	}
}

// TestBitOperations 测试位运算
func TestBitOperations(t *testing.T) {
	interp := New()

	tests := []struct {
		name     string
		expr     string
		expected interface{}
	}{
		{"Bit AND", "5 & 3", 1},
		{"Bit OR", "5 | 3", 7},
		{"Bit XOR", "5 ^ 3", 6},
		{"Shift Left", "1 << 3", 8},
		{"Shift Right", "8 >> 2", 2},
		{"Bit AND NOT", "5 &^ 3", 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := interp.EvalExpr(tt.expr)
			if err != nil {
				t.Fatalf("Error evaluating %s: %v", tt.expr, err)
			}
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestSelectStatement 测试 select 语句
func TestSelectStatement(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var ch1 = make(chan int, 1)
		var ch2 = make(chan int, 1)
		var result int
		
		func testSelect() {
			ch1 <- 1
			
			select {
			case v := <-ch1:
				result = v
			case v := <-ch2:
				result = v + 10
			}
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 调用函数
	_, err = interp.EvalExpr("testSelect()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查结果
	result, err := interp.EvalExpr("result")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 1 {
		t.Errorf("Expected 1, got %v", result)
	}
}

// TestSelectWithDefault 测试带 default 的 select
func TestSelectWithDefault(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var ch = make(chan int)
		var result int
		
		func testSelectDefault() {
			select {
			case v := <-ch:
				result = v
			default:
				result = -1
			}
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 调用函数
	_, err = interp.EvalExpr("testSelectDefault()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查结果（应该执行 default）
	result, err := interp.EvalExpr("result")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != -1 {
		t.Errorf("Expected -1, got %v", result)
	}
}

// TestFallthrough 测试 fallthrough
func TestFallthrough(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var result int
		
		func testFallthrough(x int) {
			result = 0
			switch x {
			case 1:
				result = result + 1
				fallthrough
			case 2:
				result = result + 2
			case 3:
				result = result + 3
			}
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 调用函数
	_, err = interp.EvalExpr("testFallthrough(1)")
	if err != nil {
		t.Fatalf("Error calling testFallthrough: %v", err)
	}

	// 检查结果（1 + 2 = 3，因为 fallthrough）
	result, err := interp.EvalExpr("result")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 3 {
		t.Errorf("Expected 3, got %v", result)
	}
}

// TestStringsPackage 测试 strings 包
func TestStringsPackage(t *testing.T) {
	interp := New()

	code := `
		package main
		
		import "strings"
		
		var upper = strings.ToUpper("hello")
		var contains = strings.Contains("hello world", "world")
		var joined = strings.Join([]string{"a", "b", "c"}, "-")
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查 ToUpper
	upper, err := interp.EvalExpr("upper")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if upper != "HELLO" {
		t.Errorf("Expected 'HELLO', got %v", upper)
	}

	// 检查 Contains
	contains, err := interp.EvalExpr("contains")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if contains != true {
		t.Errorf("Expected true, got %v", contains)
	}

	// 检查 Join
	joined, err := interp.EvalExpr("joined")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if joined != "a-b-c" {
		t.Errorf("Expected 'a-b-c', got %v", joined)
	}
}

// TestMathPackage 测试 math 包
func TestMathPackage(t *testing.T) {
	interp := New()

	code := `
		package main
		
		import "math"
		
		var sqrtVal = math.Sqrt(16.0)
		var absVal = math.Abs(-5.5)
		var powVal = math.Pow(2.0, 3.0)
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查 Sqrt
	sqrtVal, err := interp.EvalExpr("sqrtVal")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if sqrtVal != 4.0 {
		t.Errorf("Expected 4.0, got %v", sqrtVal)
	}

	// 检查 Abs
	absVal, err := interp.EvalExpr("absVal")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if absVal != 5.5 {
		t.Errorf("Expected 5.5, got %v", absVal)
	}

	// 检查 Pow
	powVal, err := interp.EvalExpr("powVal")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if powVal != 8.0 {
		t.Errorf("Expected 8.0, got %v", powVal)
	}
}

// TestStrconvPackage 测试 strconv 包
func TestStrconvPackage(t *testing.T) {
	interp := New()

	code := `
		package main
		
		import "strconv"
		
		var intStr = strconv.Itoa(42)
		var strInt, _ = strconv.Atoi("123")
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查 Itoa
	intStr, err := interp.EvalExpr("intStr")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if intStr != "42" {
		t.Errorf("Expected '42', got %v", intStr)
	}

	// 检查 Atoi
	strInt, err := interp.EvalExpr("strInt")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if strInt != 123 {
		t.Errorf("Expected 123, got %v", strInt)
	}
}

func loadCodes(inter *Interpreter) {
	// 从 interpreter 目录向上一级找到 examples/code
	baseDir := filepath.Join("..", "examples", "code")
	filepath.Walk(baseDir, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		// 只处理 .go 文件
		if !strings.HasSuffix(filePath, ".go") {
			return nil
		}

		code, err := os.ReadFile(filePath)
		if err != nil {
			return err
		}

		// 计算包路径（基于 go.mod 的模块名）
		// 例如：../examples/code/a/a.go -> github.com/llyb120/goscript2/examples/code/a
		relPath, _ := filepath.Rel(baseDir, filePath)
		dir := filepath.Dir(relPath)
		// 使用模块名 + 相对路径
		pkgPath := "github.com/llyb120/goscript2/examples/code/" + strings.ReplaceAll(dir, "\\", "/")

		// 使用包路径加载代码
		err = inter.LoadPackage(string(code), pkgPath)
		if err != nil {
			fmt.Println(err)
			return err
		}
		return nil
	})
}

// TestStructMethods 测试结构体方法
func TestStructMethods(t *testing.T) {
	interp := New()

	loadCodes(interp)

	code, err := os.ReadFile("test.txt")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	res, err := interp.Eval(string(code))
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	res, err = interp.EvalExpr("test()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	fmt.Println(res)
	bs, _ := json.Marshal(res)
	fmt.Println(string(bs))

	// 测试 GetName 方法
	result, err := interp.EvalExpr("person.GetName()")
	if err != nil {
		t.Fatalf("Error calling GetName: %v", err)
	}
	if result != "John" {
		t.Errorf("Expected 'John', got %v", result)
	}

	// 测试 GetAge 方法
	age, err := interp.EvalExpr("person.GetAge()")
	if err != nil {
		t.Fatalf("Error calling GetAge: %v", err)
	}
	if age != 30 {
		t.Errorf("Expected 30, got %v", age)
	}
}

// TestStructMethodsWithArgs 测试带参数的结构体方法
func TestStructMethodsWithArgs(t *testing.T) {
	interp := New()

	code := `
		package main
		
		type Calculator struct {
			Value int
		}

		func (c Calculator) Add(x int) int {
			return c.Value + x
		}

		func (c Calculator) Multiply(x int, y int) int {
			return c.Value * x * y
		}

		var calc = Calculator{Value: 10}
	`
	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 测试 Add 方法
	result, err := interp.EvalExpr("calc.Add(5)")
	if err != nil {
		t.Fatalf("Error calling Add: %v", err)
	}
	if result != 15 {
		t.Errorf("Expected 15, got %v", result)
	}

	// 测试 Multiply 方法
	result2, err := interp.EvalExpr("calc.Multiply(2, 3)")
	if err != nil {
		t.Fatalf("Error calling Multiply: %v", err)
	}
	if result2 != 60 {
		t.Errorf("Expected 60, got %v", result2)
	}
}

// TestConcurrentChannelCommunication 测试并发 channel 通信
func TestConcurrentChannelCommunication(t *testing.T) {
	interp := New()

	// 简化的并发测试：使用带缓冲的 channel 避免死锁
	code := `
		package main
		
		var result int
		var done = make(chan bool, 1)
		
		func worker() {
			result = 42
			done <- true
		}
		
		func runTest() {
			go worker()
			<-done
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 运行测试
	_, err = interp.EvalExpr("runTest()")
	if err != nil {
		t.Fatalf("Error running test: %v", err)
	}

	// 检查结果
	result, err := interp.EvalExpr("result")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 42 {
		t.Errorf("Expected 42, got %v", result)
	}
}

// TestMultipleGoroutines 测试多个 goroutine
func TestMultipleGoroutines(t *testing.T) {
	interp := New()

	// 简化测试：使用同步 channel 避免复杂的并发问题
	code := `
		package main
		
		var done1 = make(chan bool, 1)
		var done2 = make(chan bool, 1)
		var val1 int
		var val2 int
		
		func worker1() {
			val1 = 10
			done1 <- true
		}
		
		func worker2() {
			val2 = 20
			done2 <- true
		}
		
		func runWorkers() {
			go worker1()
			go worker2()
			<-done1
			<-done2
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 运行 workers
	_, err = interp.EvalExpr("runWorkers()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查结果
	result, err := interp.EvalExpr("val1 + val2")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 30 {
		t.Errorf("Expected 30, got %v", result)
	}
}

// TestBufferedChannel 测试带缓冲的 channel
func TestBufferedChannel(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var ch = make(chan int, 3)
		var result int
		
		func testBuffered() {
			ch <- 1
			ch <- 2
			ch <- 3
			
			result = <-ch + <-ch + <-ch
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	_, err = interp.EvalExpr("testBuffered()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	result, err := interp.EvalExpr("result")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 6 {
		t.Errorf("Expected 6, got %v", result)
	}
}

// TestStructWithChannels 测试结构体与 channel 结合
func TestStructWithChannels(t *testing.T) {
	interp := New()

	code := `
		package main
		
		type Message struct {
			ID   int
			Text string
		}
		
		var msgCh = make(chan Message, 1)
		var received Message
		
		func sendMessage() {
			msg := Message{ID: 1, Text: "Hello"}
			msgCh <- msg
		}
		
		func receiveMessage() {
			received = <-msgCh
		}
		
		func runMsgTest() {
			sendMessage()
			receiveMessage()
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	_, err = interp.EvalExpr("runMsgTest()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查接收到的消息
	id, err := interp.EvalExpr("received.ID")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if id != 1 {
		t.Errorf("Expected ID 1, got %v", id)
	}

	text, err := interp.EvalExpr("received.Text")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if text != "Hello" {
		t.Errorf("Expected 'Hello', got %v", text)
	}
}

// TestNestedStruct 测试嵌套结构体
func TestNestedStruct(t *testing.T) {
	interp := New()

	code := `
		package main
		
		type Address struct {
			City    string
			Country string
		}
		
		type Company struct {
			Name    string
			Address Address
		}
		
		var company = Company{
			Name: "TechCorp",
			Address: Address{City: "Beijing", Country: "China"},
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 检查嵌套字段
	city, err := interp.EvalExpr("company.Address.City")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if city != "Beijing" {
		t.Errorf("Expected 'Beijing', got %v", city)
	}

	country, err := interp.EvalExpr("company.Address.Country")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if country != "China" {
		t.Errorf("Expected 'China', got %v", country)
	}
}

// TestSliceOfStructs 测试结构体切片
func TestSliceOfStructs(t *testing.T) {
	interp := New()

	code := `
		package main
		
		type Item struct {
			Name  string
			Price int
		}
		
		var items = []Item{
			{Name: "Apple", Price: 5},
			{Name: "Banana", Price: 3},
			{Name: "Orange", Price: 4},
		}
		
		var totalPrice int
		
		func calculateTotal() {
			totalPrice = 0
			for _, item := range items {
				totalPrice = totalPrice + item.Price
			}
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	_, err = interp.EvalExpr("calculateTotal()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	result, err := interp.EvalExpr("totalPrice")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 12 {
		t.Errorf("Expected 12, got %v", result)
	}
}

// TestChannelClose 测试 channel 关闭
func TestChannelClose(t *testing.T) {
	interp := New()

	code := `
		package main
		
		var ch = make(chan int, 5)
		var count int
		
		func testClose() {
			ch <- 1
			ch <- 2
			ch <- 3
			close(ch)
			
			count = 0
			for v := range ch {
				count = count + v
			}
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	_, err = interp.EvalExpr("testClose()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	result, err := interp.EvalExpr("count")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	if result != 6 {
		t.Errorf("Expected 6, got %v", result)
	}
}

// TestEvalExprWithArgs 测试带参数的表达式求值
func TestEvalExprWithArgs(t *testing.T) {
	interp := New()

	// 测试简单算术
	result, err := interp.EvalExprWithArgs("a + b", map[string]interface{}{
		"a": 10,
		"b": 20,
	})
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != 30 {
		t.Errorf("Expected 30, got %v", result)
	}

	// 测试字符串拼接
	result, err = interp.EvalExprWithArgs("greeting + \" \" + name", map[string]interface{}{
		"greeting": "Hello",
		"name":     "World",
	})
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != "Hello World" {
		t.Errorf("Expected 'Hello World', got %v", result)
	}

	// 测试复杂表达式
	result, err = interp.EvalExprWithArgs("(x * y) + z", map[string]interface{}{
		"x": 3,
		"y": 4,
		"z": 5,
	})
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != 17 {
		t.Errorf("Expected 17, got %v", result)
	}

	// 测试布尔表达式
	result, err = interp.EvalExprWithArgs("age >= 18 && hasLicense", map[string]interface{}{
		"age":        21,
		"hasLicense": true,
	})
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != true {
		t.Errorf("Expected true, got %v", result)
	}
}

// TestBindStruct 测试结构体绑定
func TestBindStruct(t *testing.T) {
	interp := New()

	// 定义一个 Go 原生结构体
	type Config struct {
		Host    string
		Port    int
		Enabled bool
	}

	// 创建结构体实例并绑定
	config := &Config{
		Host:    "localhost",
		Port:    8080,
		Enabled: true,
	}
	interp.BindStruct("config", config)

	// 测试读取字段
	result, err := interp.EvalExpr("config.Host")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != "localhost" {
		t.Errorf("Expected 'localhost', got %v", result)
	}

	result, err = interp.EvalExpr("config.Port")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != 8080 {
		t.Errorf("Expected 8080, got %v", result)
	}

	// 测试在表达式中使用
	result, err = interp.EvalExprWithArgs("config.Port + offset", map[string]interface{}{
		"offset": 100,
	})
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != 8180 {
		t.Errorf("Expected 8180, got %v", result)
	}
}

// TestBindFunc 测试函数绑定
func TestBindFunc(t *testing.T) {
	interp := New()

	// 绑定一个简单函数
	interp.BindFunc("add", func(a, b int) int {
		return a + b
	})

	// 绑定一个字符串处理函数
	interp.BindFunc("greet", func(name string) string {
		return "Hello, " + name + "!"
	})

	// 测试调用绑定的函数
	result, err := interp.EvalExpr("add(3, 5)")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != 8 {
		t.Errorf("Expected 8, got %v", result)
	}

	result, err = interp.EvalExpr("greet(\"Alice\")")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != "Hello, Alice!" {
		t.Errorf("Expected 'Hello, Alice!', got %v", result)
	}

	// 测试在带参数表达式中使用
	result, err = interp.EvalExprWithArgs("add(x, y) * 2", map[string]interface{}{
		"x": 10,
		"y": 5,
	})
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != 30 {
		t.Errorf("Expected 30, got %v", result)
	}
}

// TestBindValue 测试值绑定
func TestBindValue(t *testing.T) {
	interp := New()

	// 绑定各种类型的值
	interp.BindValue("maxRetries", 3)
	interp.BindValue("timeout", 30.5)
	interp.BindValue("appName", "MyApp")
	interp.BindValue("debugMode", true)

	// 测试读取
	result, err := interp.EvalExpr("maxRetries")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != 3 {
		t.Errorf("Expected 3, got %v", result)
	}

	// 测试在表达式中使用
	result, err = interp.EvalExpr("maxRetries * 2")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != 6 {
		t.Errorf("Expected 6, got %v", result)
	}

	result, err = interp.EvalExpr("appName + \" v1.0\"")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != "MyApp v1.0" {
		t.Errorf("Expected 'MyApp v1.0', got %v", result)
	}
}

// TestRegisterPackage 测试注册第三方包
func TestRegisterPackage(t *testing.T) {
	interp := New()

	// 模拟注册一个第三方包（类似 gin）
	// 创建包
	pkg := interp.NewPackage("myhttp")

	// 添加函数
	pkg.AddFunction("NewServer", func(addr string) string {
		return "Server at " + addr
	})
	pkg.AddFunction("Get", func(path string) string {
		return "GET " + path
	})

	// 添加常量
	pkg.AddConstant("StatusOK", 200)
	pkg.AddConstant("StatusNotFound", 404)

	// 注册包
	interp.RegisterPackage("mycompany/myhttp", pkg)

	// 在脚本中使用
	code := `
package main

import "mycompany/myhttp"

func createServer() string {
	return myhttp.NewServer(":8080")
}

func getStatus() int {
	return myhttp.StatusOK
}
`
	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 调用函数
	result, err := interp.EvalExpr("createServer()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != "Server at :8080" {
		t.Errorf("Expected 'Server at :8080', got %v", result)
	}

	result, err = interp.EvalExpr("getStatus()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != 200 {
		t.Errorf("Expected 200, got %v", result)
	}
}

// TestRegisterFunc 测试快捷注册函数
func TestRegisterFunc(t *testing.T) {
	interp := New()

	// 使用快捷方法注册函数到包
	interp.RegisterFunc("utils/helper", "Add", func(a, b int) int {
		return a + b
	})
	interp.RegisterFunc("utils/helper", "Multiply", func(a, b int) int {
		return a * b
	})

	// 在脚本中使用
	code := `
package main

import "utils/helper"

func calc() int {
	return helper.Add(10, 5) + helper.Multiply(3, 4)
}
`
	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	result, err := interp.EvalExpr("calc()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != 27 { // 15 + 12
		t.Errorf("Expected 27, got %v", result)
	}
}

// MockAPI 模拟一个 API 服务
type MockAPI struct {
	Prefix string
}

func (m *MockAPI) Hello(name string) string {
	return m.Prefix + "Hello, " + name + "!"
}

func (m *MockAPI) Add(a, b int) int {
	return a + b
}

// TestRegisterPackageFromStruct 测试从结构体注册包
func TestRegisterPackageFromStruct(t *testing.T) {
	interp := New()

	// 创建 API 实例并注册
	api := &MockAPI{Prefix: "[API] "}
	interp.RegisterPackageFromStruct("mycompany/api", api)

	// 在脚本中使用
	code := `
package main

import "mycompany/api"

func greet() string {
	return api.Hello("World")
}

func calculate() int {
	return api.Add(100, 200)
}
`
	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	result, err := interp.EvalExpr("greet()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != "[API] Hello, World!" {
		t.Errorf("Expected '[API] Hello, World!', got %v", result)
	}

	result, err = interp.EvalExpr("calculate()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result != 300 {
		t.Errorf("Expected 300, got %v", result)
	}
}

// Router 模拟 gin.Engine 的结构
type Router struct {
	routes map[string]string
}

// GET 模拟 gin.Engine 的 GET 方法（指针接收者）
func (r *Router) GET(path string, handler string) {
	if r.routes == nil {
		r.routes = make(map[string]string)
	}
	r.routes[path] = handler
}

// POST 模拟 gin.Engine 的 POST 方法（指针接收者）
func (r *Router) POST(path string, handler string) {
	if r.routes == nil {
		r.routes = make(map[string]string)
	}
	r.routes[path] = handler
}

// GetRoutes 返回所有路由
func (r *Router) GetRoutes() map[string]string {
	return r.routes
}

// MockContext 模拟 gin.Context
type MockContext struct {
	StatusCode int
	Body       string
}

// String 模拟 gin.Context.String 方法
func (c *MockContext) String(code int, format string, values ...interface{}) {
	c.StatusCode = code
	c.Body = fmt.Sprintf(format, values...)
}

// JSON 模拟 gin.Context.JSON 方法
func (c *MockContext) JSON(code int, obj interface{}) {
	c.StatusCode = code
	c.Body = fmt.Sprintf("%v", obj)
}

// MockHandlerFunc 模拟 gin.HandlerFunc
type MockHandlerFunc func(*MockContext)

// MockRouter 模拟支持函数处理器的路由
type MockRouter struct {
	handlers map[string]MockHandlerFunc
}

// GET 接受函数处理器
func (r *MockRouter) GET(path string, handler MockHandlerFunc) {
	if r.handlers == nil {
		r.handlers = make(map[string]MockHandlerFunc)
	}
	r.handlers[path] = handler
}

// Handle 执行处理器
func (r *MockRouter) Handle(path string, ctx *MockContext) {
	if handler, ok := r.handlers[path]; ok {
		handler(ctx)
	}
}

// TestPointerReceiverMethod 测试指针接收者方法调用
func TestPointerReceiverMethod(t *testing.T) {
	interp := New()

	// 创建路由实例（模拟 *gin.Engine）
	router := &Router{routes: make(map[string]string)}

	// 绑定到解释器
	interp.BindStruct("r", router)

	// 直接调用指针方法
	_, err := interp.EvalExpr("r.GET(\"/hello\", \"helloHandler\")")
	if err != nil {
		t.Fatalf("Error calling GET: %v", err)
	}

	_, err = interp.EvalExpr("r.POST(\"/users\", \"usersHandler\")")
	if err != nil {
		t.Fatalf("Error calling POST: %v", err)
	}

	// 验证路由已添加
	if router.routes["/hello"] != "helloHandler" {
		t.Errorf("Expected route /hello to have helloHandler, got %v", router.routes["/hello"])
	}
	if router.routes["/users"] != "usersHandler" {
		t.Errorf("Expected route /users to have usersHandler, got %v", router.routes["/users"])
	}
}

// TestPointerReceiverMethodWithArgs 测试通过 EvalExprWithArgs 传递指针类型
func TestPointerReceiverMethodWithArgs(t *testing.T) {
	interp := New()

	// 创建路由实例
	router := &Router{routes: make(map[string]string)}

	// 通过参数传递
	_, err := interp.EvalExprWithArgs("r.GET(\"/api\", \"apiHandler\")", map[string]interface{}{
		"r": router,
	})
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 验证
	if router.routes["/api"] != "apiHandler" {
		t.Errorf("Expected route /api to have apiHandler, got %v", router.routes["/api"])
	}
}

// TestPointerMethodInScript 测试在脚本中调用指针方法
func TestPointerMethodInScript(t *testing.T) {
	interp := New()

	// 创建路由实例
	router := &Router{routes: make(map[string]string)}
	interp.BindStruct("app", router)

	// 执行脚本
	code := `
package main

func setupRoutes() {
	app.GET("/home", "homeHandler")
	app.GET("/about", "aboutHandler")
	app.POST("/login", "loginHandler")
}
`
	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}

	// 调用函数
	_, err = interp.EvalExpr("setupRoutes()")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	// 验证所有路由
	expected := map[string]string{
		"/home":  "homeHandler",
		"/about": "aboutHandler",
		"/login": "loginHandler",
	}
	for path, handler := range expected {
		if router.routes[path] != handler {
			t.Errorf("Expected route %s to have %s, got %v", path, handler, router.routes[path])
		}
	}
}

// TestFunctionToHandlerConversion 测试解释器函数转换为原生处理器函数
func TestFunctionToHandlerConversion(t *testing.T) {
	interp := New()

	// 注册 MockContext 类型
	interp.RegisterType("mock", "Context", reflect.TypeOf(MockContext{}))

	// 创建路由
	router := &MockRouter{handlers: make(map[string]MockHandlerFunc)}
	interp.BindStruct("app", router)

	// 定义脚本中的处理器函数
	code := `
package main

func helloHandler(c *mock.Context) {
	c.String(200, "Hello, World!")
}

func jsonHandler(c *mock.Context) {
	c.JSON(200, "success")
}
`
	// 注册 mock 包
	mockPkg := interp.NewPackage("mock")
	mockPkg.AddType("Context", reflect.TypeOf(MockContext{}))
	interp.RegisterPackage("mock", mockPkg)

	_, err := interp.Eval(code)
	if err != nil {
		t.Fatalf("Eval error: %v", err)
	}

	// 注册路由（传递解释器函数作为处理器）
	_, err = interp.EvalExpr("app.GET(\"/hello\", helloHandler)")
	if err != nil {
		t.Fatalf("Error registering route: %v", err)
	}

	_, err = interp.EvalExpr("app.GET(\"/json\", jsonHandler)")
	if err != nil {
		t.Fatalf("Error registering route: %v", err)
	}

	// 测试调用处理器
	ctx := &MockContext{}
	router.Handle("/hello", ctx)

	if ctx.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", ctx.StatusCode)
	}
	if ctx.Body != "Hello, World!" {
		t.Errorf("Expected body 'Hello, World!', got %s", ctx.Body)
	}

	// 测试 JSON 处理器
	ctx2 := &MockContext{}
	router.Handle("/json", ctx2)

	if ctx2.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", ctx2.StatusCode)
	}
	if ctx2.Body != "success" {
		t.Errorf("Expected body 'success', got %s", ctx2.Body)
	}
}
