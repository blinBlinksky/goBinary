package main;

import (
	"fmt"
	"time"
)

func main() {

	var b uint8 = 0b00000001

	for (true) {
		fmt.Printf("%08b", b)
		fmt.Printf("=%d\n", b)
		//b = b << 1; // ( try to move bits instead of incrementing them ) 
		b = b + 1
		time.Sleep(200 * time.Millisecond)
	}

}
