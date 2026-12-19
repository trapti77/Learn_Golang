package main

import "fmt"

func main() {
	fmt.Println("learning array in go.......")

	var name[5]string
	name[0]="trapti"
	name[2]="patel"

	fmt.Println("element of name arr : ",name)

	var num=[5]int{1,2,3,4,5}

	fmt.Println("element of num : ",num)
	fmt.Println("length of num ",len(num))
	fmt.Println("value of 2 name :",name[2])
}