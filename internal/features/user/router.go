package user

import "github.com/gorilla/mux"


func GetAPI(){
	router := mux.NewRouter()
	router.Path("/users").Methods("GET")
	router.Path("/users").Methods("POST")
	router.Path("/users/{id}").Methods("GET")
	router.Path("/users/{id}").Methods("PATCH")
	router.Path("/users/{id}").Methods("DELETE")
}