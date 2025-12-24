package main

import (
	"fmt"
	"sync"
	// "time"
)

func task(id int, wg *sync.WaitGroup) {
	defer wg.Done()   //defer is something which runs after the execution of function is finished, wg.Done() reduces the counter of wg by 1
	fmt.Println("doing task-", id)
}

// func main() {
// 	for i := 0; i <= 10; i++ {
// 		go task(i)   //as simple as that haha, multithreading
// 	}

// 	time.Sleep(time.Second * 3)  //this is needed because all the go routines are ended when the execution of this function where we intiialize go routine is finished, so we added a temporary sleep thing 
// }


//wait groups
func main() {
	var wg sync.WaitGroup

	for i := 0; i <= 10; i++ {
		wg.Add(1)    //increase couter of wait group by 1
		go task(i, &wg) 
	}

	wg.Wait()    //wait till the counter of wait group is 0
}