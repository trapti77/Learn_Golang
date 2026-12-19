package main

import "fmt"

func Great() {
	fmt.Println("Welcome Go Language")
}
// func add(a,b int) also   

// func add(a int,b int) int {
// 	return a+b
// } also we can write

func add(a ,b int) (result int) {
	result=a+b
	return 
}


func main()  {
	fmt.Println("I am learning Go language")
	Great()
	fmt.Println(add(2,3))
}