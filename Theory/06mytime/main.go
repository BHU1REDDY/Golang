package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("welcome to study time in golang")

	presentTime := time.Now()

	fmt.Println(presentTime) //2025-10-29 18:03:26.4622639 +0530 IST m=+0.000589301

	//**should use exact same values in format
	fmt.Println(presentTime.Format("01-02-2006")) //10-29-2025
	fmt.Println(presentTime.Format("01-02-2006 15:04:05"))//10-29-2025 18:09:09
	fmt.Println(presentTime.Format("01-02-2006 15:04:05 Monday"))//10-29-2025 18:09:59 Wednesday

	createdDate := time.Date(2020,time.August,30,12,32,32,0,time.UTC)

	fmt.Println(createdDate) // 2020-08-30 12:32:32 +0000 UTC
}