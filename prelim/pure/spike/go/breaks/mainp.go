package main

import (
	"fmt"

	"brk/logic"
)

func main() {
	func() { defer func() { fmt.Println("first call panics:", recover() != nil) }(); _, _ = logic.KeptPanics("x") }()
	n, err := logic.KeptPanics("x")
	fmt.Printf("second call gives %d, %v: a wrong answer with no error\n", n, err)
}
