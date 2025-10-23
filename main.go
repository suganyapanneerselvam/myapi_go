package main

import (
	"fmt"
	"log"
	"net/http"

	"myapi/practice/handler"
	"myapi/practice/middleware"
)

func main() {
	// Create a new ServeMux (router)
	mux := http.NewServeMux()

	// 1️⃣ Read all users - GET /users
	mux.Handle("/users", middleware.Logger(http.HandlerFunc(handler.GetUsers)))

	// 2️⃣ Add, update, delete, and get single user - /users/{id}
	mux.Handle("/users/", middleware.Logger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetUser(w, r) // GET /users/{id}
		case http.MethodPut:
			handler.UpdateUser(w, r) // PUT /users/{id}
		case http.MethodDelete:
			handler.DeleteUser(w, r) // DELETE /users/{id}
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	// 3️⃣ Add user - POST /adduser
	mux.Handle("/adduser", middleware.Logger(http.HandlerFunc(handler.AddUser)))

	// 4️⃣ Root route - just for test
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Server is working ✅")
	})

	// ✅ Start the server
	fmt.Println("Server started on port 8080 🚀")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
