package main

import "fmt"

func main() {
	fmt.Println("f() : ", f())
}

func f() (val int) {
	defer func() {
		val = recover().(int)
	}()
	panic(42)
}
