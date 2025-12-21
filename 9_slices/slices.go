package main

import (
	"fmt"
	"slices"
)

//slice -> dynamic
//most used construct in go
//extra useful methods over array
func main() {
	//uninitialized slice is nil (null)
	var nums []int
	fmt.Println(len(nums)) //size 0

	var nums2 = make([]int, 2, 3)
	//2 is the length of slice, the no of elements slice initially has which are initiliazed to 0
	//3 is the capacity of that slice, since slice is dynaic we can keep adding elements further but key thing is that the capacity will increase in terms of 3 only like it will first be 3 then if we add 1 more than that it will go to 6 directly
	fmt.Println(nums2)
	fmt.Println(len(nums2))
	fmt.Println(cap(nums2))

	nums2 = append(nums2, 2)
	nums2 = append(nums2, 3)

	fmt.Println(nums2)
	fmt.Println(len(nums2))
	fmt.Println(cap(nums2))

	nums3 := []int{}
	fmt.Println(len(nums3))
	fmt.Println(cap(nums3))


	//copy function
	var nums4 = make([]int, len(nums2))
	copy(nums4, nums2)  //dest, source
	fmt.Println(nums4)


	//slice operator
	fmt.Println(nums4[0:2])   //index 0, 1 (will not print 2nd index before 2)
	fmt.Println(nums4[1:])   //index 1 to last index

	//check if equal
	fmt.Println("isEqual-", slices.Equal(nums2, nums4))



	//2d slice

	var abcd = [][]int{{1, 2},{1}}
	fmt.Println(abcd)
}
