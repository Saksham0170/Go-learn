package main

import "fmt"

//iterating over data structures
func main() {
	nums := []int{1, 2, 3, 4}
	sum := 0

	for i, num := range nums {
		sum += num
		fmt.Println(i, num)
	}

	for _, num := range nums {
		sum += num
		fmt.Println(num)
	}

	fmt.Println("sum-", sum)

	m := map[string]string{"name": "saksham", "clg": "a"}

	for key, val := range m {
		fmt.Println(key, val)
	}

	for _, val := range m {
		fmt.Println(val)
	}

	//unicode/ ascii for each char of string
	for i, c := range "golang" {
		fmt.Println(i, c)
	}
}
