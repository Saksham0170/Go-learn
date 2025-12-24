package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func sub(a, b int) int {  //both int
	return b - a
}

func mul() (string, string, int){
	return "js", "go", 4
}

//accepts a function as input
func processIt(fn func(a int) int) int {
	return fn(1)
}

func main() {
	result := add(2, 3)
	fmt.Println(result)

	fmt.Println(sub(2, 3))

	fmt.Println(mul())
	_, lang2, _ := mul()
	fmt.Println(lang2)

	fn := func (a int) int {
		return a
	}
	fmt.Println(processIt(fn))
}