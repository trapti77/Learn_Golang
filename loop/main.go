package main

import "fmt"

func main() {

	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}

	count := 0

	// for{
	// 	fmt.Println("infinite loop")
	// 	count++
	// }

	for {
		fmt.Println("infinite loop")
		count++
		if count == 5 {
			break
		}
	}

	nums := []int{10, 20, 30, 40, 50}

	for index, value := range nums {
		fmt.Printf("index %d value %d\n", index, value)
	}

	data:="hello world"

	for index,char:=range data{
		fmt.Printf("index %d char %c\n",index,char)
	}
}
