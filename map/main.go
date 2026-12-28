package main

import "fmt"

func main() {
	stdMarks:=make(map[string]int)

	stdMarks["trapti"]=100;
	stdMarks["tp"]=90
	stdMarks["pp"]=80

	fmt.Println("marks of trapti : ",stdMarks["trapti"])
	delete(stdMarks,"pp")
	fmt.Println("marks of pp : ",stdMarks["pp"])

	grades,exists:=stdMarks["pp"]

	fmt.Println("marks of pp : ",grades,"   ",exists);
     

	for index,value:=range stdMarks{
		fmt.Println("marks of std : ",index,"   ",value);
	}

	mp:=map[string]int{
		"a":67,
		"b":68,
		"c":69,
 	}

	for index,value:=range mp{
		fmt.Println("value : ",index,"   ",value);
	}
}