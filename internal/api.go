package internal

import "github.com/gorilla/mux"


func GetAPI(){
	router := mux.NewRouter()
	router.Path("/tasks").Methods("GET")
	router.Path("/tasks").Methods("POST")
	router.Path("/tasks/{id}").Methods("GET")
	router.Path("/tasks/{id}").Methods("PATCH")
	router.Path("/tasks/{id}").Methods("DELETE")
}