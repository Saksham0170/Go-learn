package main

import (
	"fmt"
	"maps"
)

func main() {
	m := make(map[string]string) //[key] value

	//setting an element
	m["name"] = "golang"
	m["other"] = "go"

	//get
	fmt.Println(m["name"], m["other"])
	fmt.Println(m["a"]) //it returns empty value- false for bool, 0 for int, empty string for string

	//len
	fmt.Println(len(m))

	//delete
	delete(m, "name")

	fmt.Println(m) //complete map print

	n := map[string]int{"price": 1, "rate": 2}
	fmt.Println(n)

	//val and doesExist
	val, doesExist := n["pric"]
	fmt.Println(val, doesExist)

	n2 := map[string]int{"price": 1, "rate": 2}
	//check equal
	fmt.Println(maps.Equal(n, n2))
}
