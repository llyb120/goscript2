package main

import (
	"fmt"

	"github.com/llyb120/goscript2/interpreter"
)

func main() {
	// 创建解释器
	interp := interpreter.New()

	// 示例: Goroutine 和 Channel
	fmt.Println("=== Goroutine 和 Channel 示例 ===")

	code := `
		package main
		
		var ch = make(chan int, 10)
		var done = make(chan bool)
		
		func producer() {
			for i := 1; i <= 5; i++ {
				ch <- i
			}
			close(ch)
		}
		
		var sum int
		
		func consumer() {
			sum = 0
			for n := range ch {
				sum = sum + n
			}
			done <- true
		}
		
		func run() int {
			go producer()
			go consumer()
			<-done
			return sum
		}
	`

	_, err := interp.Eval(code)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		return
	}

	result, err := interp.EvalExpr("run()")
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		return
	}

	fmt.Printf("计算结果: %v\n", result)
	fmt.Println("(应该是 1+2+3+4+5 = 15)")
}
