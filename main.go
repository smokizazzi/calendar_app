package main

import (
	"calendarApp/calendar"
	"fmt"
)

func main() {
	e1, err := calendar.AddEvent("wokr", "02/02/2027")
	if err != nil {
		fmt.Println("error:", err)
	}
	err = calendar.ShowEvents()
	if err != nil {
		fmt.Println("error:", err)
	}
	err = calendar.DeleteEvent(e1.ID)
	if err != nil {
		fmt.Println("error:", err)
	}
}
