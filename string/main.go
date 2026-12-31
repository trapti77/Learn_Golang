package main

import (
	"fmt"
	"strings"
)

func main() {
	str := "str,str,str"

	parts := strings.Split(str,",");
	countstr:=strings.Count(str,"str")
	fmt.Println("parts  : ",parts);
	fmt.Println("parts  : ",countstr);

    str="             hello   go!  "  //here str overrite not initialize
	
    trimmed:=strings.TrimSpace(str)
	fmt.Println("parts  : ",trimmed);

   str1:="first"
   str2:="last"
   result:=strings.Join([]string{str1,str2,"patel"}," ")
	
	fmt.Println("result  : ",result);
    
}