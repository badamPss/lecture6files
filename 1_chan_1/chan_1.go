package main

import (
	"fmt"
)

var ch3 chan int

func main() {
	ch1 := make(chan int)

	go func(in chan int) {
		fmt.Println("GO: before read from chan")
		val := <-in
		val2 := <-in
		fmt.Println("GO: get from chan", val)
		fmt.Println("GO: get from chan", val2)
		fmt.Println("GO: after read from chan")
	}(ch1)
	fmt.Println("MAIN: before put to chan")
	// time.Sleep(1000 * time.Millisecond)

	ch1 <- 42
	ch1 <- 43
	//ch1 <- 100500
	close(ch1)
	fmt.Println("MAIN: after put to chan")
	fmt.Scanln()
}
