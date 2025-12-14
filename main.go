package main

import (
	"fmt"
	"os"

	"github.com/llyb120/goscript2/interpreter"
)

func main() {
	// 创建解释器
	interp := interpreter.New()

	// 示例代码
	code := `
package main

func main() {
	x := 10
	y := 20
	z := x + y
	println(z)
}
`

	// 执行代码
	if _, err := interp.Eval(code); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
