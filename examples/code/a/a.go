package a

import (
	"encoding/json"
	"fmt"
)

func A() {
	fmt.Println("a called")
}

func AA[T any](m map[string]any) T {
	var t T
	bs, _ := json.Marshal(m)
	json.Unmarshal(bs, &t)
	return t
}
