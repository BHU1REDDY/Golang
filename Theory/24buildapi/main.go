package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type Course struct {
	CourseId    string  `json:"courseid"`
	CourseName  string  `json:"coursename"`
	CoursePrice int  `json:"price"`
	Author      *Author `json:"author"`
}

type Author struct {
	Fullname string `json:"fullname"`
	Website  string `json:"website"`
}

// fake DB
var courses []Course

// middleware , helper - file
func (c *Course) IsEmpty() bool {
	return c.CourseId == "" && c.CourseName == ""
}

func main() {
	fmt.Println("API")
	r := mux.NewRouter()

	courses = append(courses, Course{CourseId: "2",CourseName: "react",CoursePrice: 299,Author: &Author{Fullname: "Bhuvan",Website: "www.bhuvan.com"}})
	courses = append(courses, Course{CourseId: "2",CourseName: "react",CoursePrice: 299,Author: &Author{Fullname: "Bhuvan",Website: "www.bhuvan.com"}})

	//routing
	r.HandleFunc("/",ServeHome).Methods("GET")
	r.HandleFunc("/courses",getAllCourses).Methods("GET")
	r.HandleFunc("/course/{id}",GetOneCourse).Methods("GET")
	r.HandleFunc("/course",CreateOneCourse).Methods("POST")
	r.HandleFunc("/course/{id}",UpdateOneCourse).Methods("PUT")

	//listen to a port
	log.Fatal(http.ListenAndServe(":4000",r))
}

func ServeHome(w http.ResponseWriter,r *http.Request) {
	w.Write([]byte("<h1>welcome<h1>"))
}

func getAllCourses (w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(courses)
	/*
	data, err := json.Marshal(courses) // Convert Go → JSON bytes
    if err != nil {
	 fmt.Println("error")
    }
    w.Write(data) // Send JSON to client
	*/
}

func GetOneCourse(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	// grab id from request

	params :=mux.Vars(r)

	for _,course := range courses{
		if course.CourseId == params["id"]{
			json.NewEncoder(w).Encode(course)
			return
		}
	}
	json.NewEncoder(w).Encode("No course found")	
}


func CreateOneCourse(w http.ResponseWriter,r *http.Request)  {
	w.Header().Set("Content-Type","application/json")

	// if body is empty
	if r.Body == nil{
		json.NewEncoder(w).Encode("please send data")
	}
	// if body is - {}
	var course Course

	_=json.NewDecoder(r.Body).Decode(&course)

	if course.IsEmpty(){
		json.NewEncoder(w).Encode("please send data")
		return
	}

	rand.Seed(time.Now().Unix())
	course.CourseId = strconv.Itoa(rand.Intn(100))
	courses = append(courses, course)
	json.NewEncoder(w).Encode(course)
}

func UpdateOneCourse(w http.ResponseWriter,r *http.Request)  {
	w.Header().Set("Content-Type","application/json")

	// grab course id
	params := mux.Vars(r)

	for index,course := range(courses){
		if course.CourseId == params["id"]{
			courses = append(courses[:index],courses[index+1:]...)
			var course Course
			json.NewDecoder(r.Body).Decode(&course)
			course.CourseId = params["id"]
			courses = append(courses, course)
			json.NewEncoder(w).Encode(course)
		}
	}
}

func DeleteOneCourse(w http.ResponseWriter,r *http.Request)  {
	w.Header().Set("Content-Type","application/json")

	params:= mux.Vars(r)

	for index,course := range(courses){
		if course.CourseId == params["id"]{
			courses = append(courses[:index],courses[index+1:]...)
			break
		}
	}


}