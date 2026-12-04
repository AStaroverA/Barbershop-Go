package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type User struct {
	UserID       uint
	UserRole     string
	UserPassword string
	UserName     string
	UserPhone    string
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

func initDB() {
	var err error
	db, err = gorm.Open(sqlite.Open("barbershop.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}
	err = db.AutoMigrate(&User{}, &Employee{}, &Service{}, &Appointment{})
	if err != nil {
		log.Fatal("failed to migrate:", err)
	}
	log.Println("Database connected and migrated")
}

func setTestData() {
	var count int64
	db.Model(&Service{}).Count(&count)
	if count > 0 {
		return
	}
	db.Create(&Service{ServiceName: "Haircut", ServicePrice: "500"})
	db.Create(&Service{ServiceName: "Coloring", ServicePrice: "1500"})
	db.Create(&User{UserName: "Ivan1", UserPhone: "+79001111111", UserRole: "client", UserPassword: "111111"})
	db.Create(&Employee{EmployeeName: "Petr1", EmployeePhone: "+79151111111"})
	log.Println("Test data seeded")
}

var db *gorm.DB

func main() {
	initDB()
	setTestData()
	handleRequest()

}
