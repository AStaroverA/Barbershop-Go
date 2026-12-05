package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type User struct {
	UserID       uint `gorm:"primaryKey"`
	UserRole     string
	UserPassword string
	UserName     string
	UserPhone    string
}

type Employee struct {
	EmployeeID    uint `gorm:"primaryKey"`
	EmployeeName  string
	EmployeePhone string
}

type Service struct {
	ServiceID    uint `gorm:"primaryKey"`
	ServiceName  string
	ServicePrice string
}

type Appointment struct {
	AppointmentID       uint `gorm:"primaryKey"`
	UserID              uint
	ServiceID           uint
	EmployeeID          uint
	AppointmentDateTime time.Time

	User     User     `gorm:"foreignKey:UserID;references:UserID"`
	Service  Service  `gorm:"foreignKey:ServiceID;references:ServiceID"`
	Employee Employee `gorm:"foreignKey:EmployeeID;references:EmployeeID"`
}

func home_page(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello site!")
}

func appointments_page(w http.ResponseWriter, r *http.Request) {
	roleCookie, _ := r.Cookie("role")
	idCookie, _ := r.Cookie("user_id")

	var appointments []Appointment
	query := db.Preload("User").Preload("Service").Preload("Employee")

	role := "client"
	if roleCookie != nil {
		role = roleCookie.Value
	}

	if role == "admin" {
		query.Find(&appointments)
	} else {
		userID, _ := strconv.Atoi(idCookie.Value)
		query.Where("user_id = ?", userID).Find(&appointments)
	}

	data := map[string]interface{}{
		"Appointments": appointments,
		"Role":         role,
	}

	tmpl, err := template.ParseFiles("templates/appointments.html")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
}

func loginPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl, err := template.ParseFiles("templates/login.html")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		tmpl.Execute(w, nil)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")

	var user User
	result := db.Where("user_name = ?", username).First(&user)
	if result.Error != nil || user.UserPassword != password {
		http.Error(w, "Неверное имя или пароль", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "user_id", Value: fmt.Sprintf("%d", user.UserID), Path: "/", MaxAge: 86400, HttpOnly: true})
	http.SetCookie(w, &http.Cookie{Name: "role", Value: user.UserRole, Path: "/", MaxAge: 86400, HttpOnly: true})
	http.Redirect(w, r, "/appointments", http.StatusSeeOther)
}

func newAppointmentPage(w http.ResponseWriter, r *http.Request) {
	var users []User
	var services []Service
	var employees []Employee

	db.Where("user_role = ?", "client").Find(&users)
	db.Find(&services)
	db.Find(&employees)

	data := map[string]interface{}{
		"Users":     users,
		"Services":  services,
		"Employees": employees,
	}
	tmpl, err := template.ParseFiles("templates/appointment_form.html")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	tmpl.Execute(w, data)
}

func createAppointment(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/appointments/new", http.StatusSeeOther)
		return
	}

	userID, _ := strconv.Atoi(r.FormValue("user_id"))
	serviceID, _ := strconv.Atoi(r.FormValue("service_id"))
	employeeID, _ := strconv.Atoi(r.FormValue("employee_id"))
	datetimeStr := r.FormValue("datetime")

	dt, err := time.Parse("2006-01-02T15:04", datetimeStr)
	if err != nil {
		http.Error(w, "Неверный формат даты и времени", http.StatusBadRequest)
		return
	}

	db.Create(&Appointment{
		UserID:              uint(userID),
		ServiceID:           uint(serviceID),
		EmployeeID:          uint(employeeID),
		AppointmentDateTime: dt,
	})

	http.Redirect(w, r, "/appointments", http.StatusSeeOther)
}

func deleteAppointment(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	db.Delete(&Appointment{}, id)
	http.Redirect(w, r, "/appointments", http.StatusSeeOther)
}

func editAppointmentPage(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	var appointment Appointment
	db.First(&appointment, id)
	var users []User
	var services []Service
	var employees []Employee
	db.Where("user_role = ?", "client").Find(&users)
	db.Find(&services)
	db.Find(&employees)

	data := map[string]interface{}{
		"Appointment": appointment,
		"Users":       users,
		"Services":    services,
		"Employees":   employees,
	}

	tmpl, err := template.ParseFiles("templates/appointment_edit.html")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	tmpl.Execute(w, data)
}

func updateAppointment(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/appointments", http.StatusSeeOther)
		return
	}

	id, _ := strconv.Atoi(r.FormValue("id"))
	userID, _ := strconv.Atoi(r.FormValue("user_id"))
	serviceID, _ := strconv.Atoi(r.FormValue("service_id"))
	employeeID, _ := strconv.Atoi(r.FormValue("employee_id"))
	datetimeStr := r.FormValue("datetime")

	dt, err := time.Parse("2006-01-02T15:04", datetimeStr)
	if err != nil {
		http.Error(w, "Неверный формат даты и времени", http.StatusBadRequest)
		return
	}

	db.Model(&Appointment{}).Where("appointment_id = ?", id).Updates(map[string]interface{}{
		"user_id":               uint(userID),
		"service_id":            uint(serviceID),
		"employee_id":           uint(employeeID),
		"appointment_date_time": dt,
	})

	http.Redirect(w, r, "/appointments", http.StatusSeeOther)
}

func AuthRequired(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("user_id")
		if err != nil || cookie.Value == "" {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func AdminOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("role")
		if err != nil || cookie.Value != "admin" {
			http.Error(w, "Доступ запрещён", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func handleRequest() {
	http.HandleFunc("/", home_page)
	http.HandleFunc("/appointments", AuthRequired(appointments_page))
	http.HandleFunc("/appointments/new", AuthRequired(AdminOnly(newAppointmentPage)))
	http.HandleFunc("/appointments/create", AuthRequired(AdminOnly(createAppointment)))
	http.HandleFunc("/appointments/delete", AuthRequired(AdminOnly(deleteAppointment)))
	http.HandleFunc("/appointments/edit", AuthRequired(AdminOnly(editAppointmentPage)))
	http.HandleFunc("/appointments/update", AuthRequired(AdminOnly(updateAppointment)))
	http.HandleFunc("/login", loginPage)
	log.Fatal(http.ListenAndServe(":4200", nil))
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

	service1 := Service{ServiceName: "Haircut", ServicePrice: "500"}
	user1 := User{UserName: "Ivan1", UserPhone: "+79001111111", UserRole: "client", UserPassword: "111111"}
	user2 := User{UserName: "Ivan2", UserPhone: "+79002222222", UserRole: "client", UserPassword: "222222"}
	user3 := User{UserName: "Adam1", UserPhone: "+79211111111", UserRole: "admin", UserPassword: "111111"}

	employee1 := Employee{EmployeeName: "Petr1", EmployeePhone: "+79151111111"}

	db.Create(&service1)
	db.Create(&user1)
	db.Create(&user2)
	db.Create(&user3)
	db.Create(&employee1)

	db.Create(&Appointment{
		UserID:              user1.UserID,
		ServiceID:           service1.ServiceID,
		EmployeeID:          employee1.EmployeeID,
		AppointmentDateTime: time.Now().Add(24 * time.Hour),
	})
	log.Printf("Before second appointment: user2.ID=%d, service1.ID=%d, employee1.ID=%d",
		user2.UserID, service1.ServiceID, employee1.EmployeeID)
	db.Create(&Appointment{
		UserID:              user2.UserID,
		ServiceID:           service1.ServiceID,
		EmployeeID:          employee1.EmployeeID,
		AppointmentDateTime: time.Now().Add(25 * time.Hour),
	})
	log.Printf("Test data seeded: UserID=%d, ServiceID=%d, EmployeeID=%d\n", user1.UserID, service1.ServiceID, employee1.EmployeeID)
}

var db *gorm.DB

func main() {
	initDB()
	setTestData()
	handleRequest()

}
