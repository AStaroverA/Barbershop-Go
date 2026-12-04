package main

import (
	"fmt"
	"net/http"
	"time"
)

type User struct {
	UserID    uint
	UserName  string
	UserPhone string
}

type Employee struct {
	EmployeeID    uint
	EmployeeName  string
	EmployeePhone string
}

type Service struct {
	ServiceID    uint
	ServiceName  string
	ServicePrice string
}

type Appointment struct {
	AppointmentID       uint
	UserID              uint
	ServiceID           uint
	EmployeeID          uint
	AppointmentDateTime time.Time
}

func home_page(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello site!")
}

func services_page(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello services!")
}

func handleRequest() {
	http.HandleFunc("/", home_page)
	http.HandleFunc("/services", services_page)
	http.ListenAndServe(":4200", nil)
}

func main() {
	handleRequest()

}
