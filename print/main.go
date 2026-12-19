package main

import "fmt"

func main() {
	age := 23
	name := "tapti"
	height := 5.2

	fmt.Println("age : ",age," name : ",name," height : ",height)

	fmt.Printf("age %d\n",age)
	fmt.Printf("height %.2f\n",height)
	fmt.Printf("type of %T\n",name)
	fmt.Printf("name %s",name)

}