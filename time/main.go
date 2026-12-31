package main

import (
	"fmt"
	"time"
)

func main() {
	currTime := time.Now()

	fmt.Println("curr time : ",currTime);
	fmt.Printf("curr time  type : %T\n ",currTime);

	formatTime:=currTime.Format(" 2006/01/02, Monday")
	formatTime1:=currTime.Format(" 02-01-2006, 3:04 PM")

	//02-01-2006 fix format for get real date
	//3:04  also fixed
	//PM also by default fixed
	//Monday also fixed 


	fmt.Println("curr time : ",formatTime);
	fmt.Println("curr time : ",formatTime1);

   layout_str:="02-01-2006"
   datestr:="31-12-2026"

   formatted_time,_:=time.Parse(layout_str,datestr)

   fmt.Println("formatted time : ",formatted_time)
   
   //ad one more day in currentTime

   new_date:=currTime.Add(48*time.Hour)

   fmt.Println("new Date : ",new_date)

   format_new_date:=new_date.Format("2006-01-02, Monday")

   fmt.Println("new format  Date : ",format_new_date)

}