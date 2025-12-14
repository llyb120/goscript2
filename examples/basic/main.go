package main

import (
	"fmt"

	"github.com/llyb120/goscript2/interpreter"
)

func main() {
	// 创建解释器
	interp := interpreter.New()

	// 示例 1: 基本算术运算
	fmt.Println("=== 示例 1: 基本算术运算 ===")
	result, err := interp.EvalExpr("10 + 20 * 3")
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		fmt.Printf("10 + 20 * 3 = %v\n", result)
	}

	// 示例 2: 变量声明和使用
	fmt.Println("\n=== 示例 2: 变量声明和使用 ===")
	code := `
		package main
		var x = 10
		var y = 20
		var sum = x + y
	`
	_, err = interp.Eval(code)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		sum, _ := interp.EvalExpr("sum")
		fmt.Printf("x + y = %v\n", sum)
	}

	// 示例 3: 函数定义和调用
	fmt.Println("\n=== 示例 3: 函数定义和调用 ===")
	code = `
		package main
		
		func factorial(n int) int {
			if n <= 1 {
				return 1
			}
			return n * factorial(n - 1)
		}
	`
	_, err = interp.Eval(code)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		result, _ := interp.EvalExpr("factorial(5)")
		fmt.Printf("5! = %v\n", result)
	}

	// 示例 4: 切片操作
	fmt.Println("\n=== 示例 4: 切片操作 ===")
	code = `
		package main
		var numbers = []int{1, 2, 3, 4, 5}
	`
	_, err = interp.Eval(code)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		length, _ := interp.EvalExpr("len(numbers)")
		fmt.Printf("切片长度: %v\n", length)
	}

	// 示例 5: Map 操作
	fmt.Println("\n=== 示例 5: Map 操作 ===")
	code = `
		package main
		var ages = map[string]int{
			"Alice": 25,
			"Bob": 30,
			"Charlie": 35,
		}
	`
	_, err = interp.Eval(code)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		age, _ := interp.EvalExpr(`ages["Alice"]`)
		fmt.Printf("Alice的年龄: %v\n", age)
	}

	// 示例 6: 结构体
	fmt.Println("\n=== 示例 6: 结构体 ===")
	code = `
		package main
		
		type Point struct {
			X int
			Y int
		}
		
		var p = Point{X: 10, Y: 20}
	`
	_, err = interp.Eval(code)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		x, _ := interp.EvalExpr("p.X")
		y, _ := interp.EvalExpr("p.Y")
		fmt.Printf("点坐标: (%v, %v)\n", x, y)
	}

	// 示例 7: 循环
	fmt.Println("\n=== 示例 7: 循环 ===")
	code = `
		package main
		
		var sum int
		
		func calculate() int {
			sum = 0
			for i := 1; i <= 100; i++ {
				sum = sum + i
			}
			return sum
		}
	`
	_, err = interp.Eval(code)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		result, _ := interp.EvalExpr("calculate()")
		fmt.Printf("1 到 100 的和: %v\n", result)
	}

	// 示例 8: 闭包
	fmt.Println("\n=== 示例 8: 闭包 ===")
	code = `
		package main
		
		func makeAdder(x int) func(int) int {
			return func(y int) int {
				return x + y
			}
		}
		
		var add5 = makeAdder(5)
	`
	_, err = interp.Eval(code)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		result, _ := interp.EvalExpr("add5(10)")
		fmt.Printf("add5(10) = %v\n", result)
	}
}
