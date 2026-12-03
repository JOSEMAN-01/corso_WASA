package main

import (
	"fmt"
)

func Concurrency() {
	/****************** CHANNELS *****************/
	fmt.Println("/****************** CHANNELS *****************/")
	//buffered channels
	var valueChannel = make(chan int, 5)
	valueChannel <- 2
	x := <-valueChannel
	fmt.Println(x)
	insertFn := func() {
		valueChannel <- 4
	}
	go insertFn() //go routine (lightweight thread)
	x = <-valueChannel
	fmt.Println(x)
	//SELECT: To read the first channel available
	buffered := make(chan string, 3)
	unbuffered := make(chan string)

	buffered <- "ready from buffered" //goroutine is not necessary here
	//unbuffered channels ALWAYS block, so goroutines are necessary
	go func() {
		unbuffered <- "ready from unbuffered"
	}()

	select {
	case msg := <-buffered:
		fmt.Println(msg)
	case msg := <-unbuffered:
		fmt.Println(msg)
		//default: makes the SELECT a non-blocking operation
	}

}
