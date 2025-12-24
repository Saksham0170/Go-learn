package main

import "fmt"

func main() {
	//go only has for loop, no while or any other loop

	//while kinda loop
	i := 1
	for i <= 3 {
		fmt.Println(i)
		// i++  // i = i + 1
		i += 1
	}

	for (i <= 6) {   //works but not preferred
		fmt.Println(i)
		// i++  // i = i + 1
		i += 1
	}

	// for {   //infinite loop
	// 	fmt.Println(i)
	// }


	//classic for loop

	for j := 0; j < 3; j++ {  
		if j == 2 {
			break
		}
		if (j == 0) {    //dont do it, even if it works it's not expected while working with go, dont use () in go
			continue
		}
		fmt.Println("loop-", j)
	}


	for i:= range 11 {    //0 to 11-1
		fmt.Println(i)
	}

}
