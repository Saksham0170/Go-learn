package main

import "fmt"

func main() {
	var nums [4]int   //it has zeroed values intially, all the values are 0 in case of int, for bool- false, for string it's empty string
	nums[0] = 1
	nums[2] = 1
	fmt.Println(len(nums))  //prints 4

	fmt.Println(nums[2])   
	fmt.Println(nums)  //prints whole array

	//initialize and assign values
	num := [3]int{1, 2, 3}
	fmt.Println(num)

	//2-d arrays
	arr2d := [2][2]int{{2, 3}, {4, 5}}
	fmt.Println(arr2d)
	//array mien we need to tell the size priorly


	//Slices solve that	


}