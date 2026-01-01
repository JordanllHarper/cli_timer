package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gen2brain/beeep"
)

func main() {

	for {
		t := time.NewTimer(30 * time.Minute)

		fmt.Println("New timer started")

		<-t.C

		if err := beeep.Notify("Timer finished", "Acknowledge timer to restart", ""); err != nil {
			log.Fatalln(err)
		}

		// timer finished
		fmt.Println("Timer finished at", time.Now())
		fmt.Println("Press any key to restart or ctrl+c to quit")

		fmt.Scanln()
	}
}
