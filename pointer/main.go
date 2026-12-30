package main

import "fmt"

func main() {
	// var num int = 2
	// var ptr *int
	num:=2
	ptr:= &num

	fmt.Println("num : ",num)
	fmt.Println("ptr : ",ptr)
	fmt.Println("ptr : ",*ptr)

	var ptr1*int  //default value pointer ka nil hota hai
	fmt.Println("ptr : ",ptr1)


}