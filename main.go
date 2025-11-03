package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	_ "devsecops_demo/docs" // swag docs

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title DevSecOps Demo API
// @version 1.0
// @description Simple Go API for DevSecOps practice

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

var users = []User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
}

// @Summary Get all users
// @Description Retrieve list of all users
// @Tags users
// @Produce json
// @Success 200 {array} User
// @Router /user [get]
func getUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func main() {
	http.HandleFunc("/user", getUsers)

	// Swagger UI
	http.Handle("/swagger/", httpSwagger.WrapHandler)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
