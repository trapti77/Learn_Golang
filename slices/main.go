package main

import "fmt"

func main() {
	// num := []int{1, 2, 3, 4, 5}

	// fmt.Println("elements : ",num)
	// num=append(num,6,7,8,9)
	// fmt.Println("after append : ",num)
	// fmt.Println("length : ",len(num))
	// fmt.Printf("number has data type %T\n",num)
	// fmt.Println("capacity :",cap(num))

	nums:=make([]int,3,5)
    nums=append(nums, 4)
	nums=append(nums, 98)
	nums=append(nums, 6)//capacity increase by doing double
	fmt.Println("nums : ",nums)
	fmt.Println("length : ",len(nums))
	fmt.Println("capacity : ",cap(nums))

	
}