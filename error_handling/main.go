package main

import "fmt"

// func divide(a,b float64)(float64,error)  {
// 	if(b<=0){
// 		return 0,fmt.Errorf("value should be greater than 0")
// 	}
//      return a/b,nil
// }

func divide(a,b float64)(float64,string)  {
	if(b<=0){
		return 0,"value should be greater than 0"
	}
     return a/b,"nil"
}
func main() {
	fmt.Println("started error handling in the functions")
    // ans,_:=divide(10,4)
    ans,err:=divide(10,0)
	// if(err!=nil){
	// 	fmt.Println("Invalid Input")
	// }
	if(err!="nil"){
		fmt.Println("Invalid Input")
	}

	fmt.Println("division of two number : ",ans)
}