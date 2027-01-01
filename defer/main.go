package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func main() {
	fmt.Println("start")
	defer fmt.Println("middle")
	defer fmt.Println(add(4, 5))
	fmt.Println("end")
}

//means jiske ange defer laga hoga wo
//main function ke completely execute hone ke baad execute hota hai mtlb last me
//and note-: yadi 2 ya usse jayda defer hote hai  then ye sabhi ko top se stack me store krta jata hai
// and at last top se executre krke pop krta jata hai
// means jo last me add hoga wahi pehle execute hoga
