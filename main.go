package main

import (
	"fmt"
	"learn_Go/myutil"
)

func main(){
	fmt.Println("start learn go............")
	myutil.PrintMessage("hello trapti ")

	var name string="trapti"
	var age int=23
	var height float64=50.2
	var hello bool=true
	var course="btech"
	const pi=3.14
	fmt.Println(name)
	fmt.Println(age)
	fmt.Println(height)
	fmt.Println(course)
	fmt.Println(hello)
	fmt.Println(pi)

	//shorthand for variable declaration

	person:="person1"
	fmt.Println(person)
}