package main

import "fmt"

func main() {
	x := 11
	if x > 10 && x < 100 {
		fmt.Println("x is greater than 10")
	} else if x > 5 {
		fmt.Println("greater than 10 less 5")
	} else {
		fmt.Println("less than 5")
	}
}
