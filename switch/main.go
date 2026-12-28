package main

import "fmt"

func main() {
	day := 8

	switch day {
	case 1, 9, 10:
		fmt.Println("monday")
	case 2:
		fmt.Println("tuesday")
	case 3:
		fmt.Println("wednesday")
	case 4:
		fmt.Println("thursday")
	case 5:
		fmt.Println("friday")
	case 6:
		fmt.Println("Saturday")
	case 7:
		fmt.Println("sunday")
	default:
		fmt.Println("unknown day")
	}

	temp := 11
	switch {
	case temp > 10:
		fmt.Println("temp greater than 11")
	default:
		fmt.Println("temp less than 10")

	}

}
