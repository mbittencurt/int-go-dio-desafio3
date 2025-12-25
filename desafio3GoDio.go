package main

import (
	"fmt"
	"time"
)

func pong(c chan string, turno chan bool){
	for {
		<- turno
		c <- "pong"
		time.Sleep(2 * time.Second)
		turno <- true
	}
}

func ping(c chan string, turno chan bool){
	for {
		<- turno
		c <- "ping"
		time.Sleep(2 * time.Second)
		turno <- true

	}
}


func main (){
	c := make(chan string)
	turno := make(chan bool)

	go pong(c, turno)
	go ping(c, turno)

	turno <- true

	for {
		fmt.Println(<-c)
	}

}