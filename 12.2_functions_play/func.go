package main

import "fmt"

//returns a function, accept nothing
func play ()func (a int) int {
	return func (a int)	int {
		return 5
	}
}

func main(){
	fn := play()
	fmt.Println(fn(2))
}