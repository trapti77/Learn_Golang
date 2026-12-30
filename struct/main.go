package main

import "fmt"

type Person struct {
	name string
	age  int
}

type Work struct{
	workname string
}

type Employee struct{
	empdetails Person
	work Work
}



func main() {
	var p1 Person

	// fmt.Println("person : ",p1); //0

	// fmt.Println("name : ",p1.name);
	// fmt.Println("age : ",p1.age);//0

	p1.name="trapti"
	p1.age=23

	fmt.Println("name : ",p1.name);
	fmt.Println("age : ",p1.age);
	p2:=Person{
		name:"sk",
		age:21,
	}

	fmt.Println("person2: ",p2)

	var p3=new(Person);
	p3.name="mn"
	p3.age=35

	fmt.Println("person2: ",p3)

	var emp Employee

	emp.empdetails.name="heeralal"
	emp.empdetails.age=40
	emp.work.workname="worker"

	fmt.Println("person2: ",emp)

}