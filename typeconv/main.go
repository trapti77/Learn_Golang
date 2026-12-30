package main

import (
	"fmt"
	"strconv"
)

func main() {
	num := 12

	fmt.Printf("type of num : %T\n", num)

	var fnum float64 = float64(num)
	fmt.Printf("type of fnum : %T\n", fnum)

	str := strconv.Itoa(num)

	fmt.Printf("type of fnum : %T\n", str)

	num_str := "1234"

	numb, _ := strconv.Atoi(num_str)

	fmt.Printf("type of fnum : %T\n", numb)
    
	num_st:="12.5"
	num_float,_:=strconv.ParseFloat(num_st,64)

	fmt.Printf("type of fnum : %T\n", num_float)

}
