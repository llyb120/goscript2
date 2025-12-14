package main

import (
	"fmt"
	"reflect"

	"github.com/llyb120/goscript2/interpreter"
	"github.com/llyb120/goscript2/runtime"
)

// 自定义类型和方法
type Calculator struct {
	Value int
}

func (c *Calculator) Add(n int) int {
	c.Value += n
	return c.Value
}

func (c *Calculator) Multiply(n int) int {
	c.Value *= n
	return c.Value
}

func (c Calculator) GetValue() int {
	return c.Value
}

func main() {
	// 创建解释器
	interp := interpreter.New()

	// 注册自定义包
	pkg := runtime.NewPackage("mycalc")

	// 注册类型
	pkg.AddType("Calculator", reflect.TypeOf(Calculator{}))

	// 注册构造函数
	pkg.AddFunction("NewCalculator", func(initial int) *Calculator {
		return &Calculator{Value: initial}
	})

	// 注册包
	interp.GetEnvironment().Packages.Register("mycalc", pkg)

	fmt.Println("=== 反射和自定义类型示例 ===")

	// 使用自定义类型
	code := `
		package main
		
		import "mycalc"
		
		var calc = mycalc.NewCalculator(10)
	`

	_, err := interp.Eval(code)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		return
	}

	// 调用方法
	result1, err := interp.EvalExpr("calc.Add(5)")
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		return
	}
	fmt.Printf("calc.Add(5) = %v\n", result1)

	result2, err := interp.EvalExpr("calc.Multiply(2)")
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		return
	}
	fmt.Printf("calc.Multiply(2) = %v\n", result2)

	result3, err := interp.EvalExpr("calc.GetValue()")
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		return
	}
	fmt.Printf("calc.GetValue() = %v\n", result3)
}
