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

	// Register routes with middleware
	mux.Handle("/users", middleware.Logger(http.HandlerFunc(handler.GetUsers)))       // GET /users
	mux.Handle("/adduser", middleware.Logger(http.HandlerFunc(handler.AddUser)))     // POST /adduser
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {                   // Root route
		fmt.Fprintln(w, "Server is working ✅")
	})

	// Start the server
	fmt.Println("Server started on port 8080 🚀")
	log.Fatal(http.ListenAndServe(":8080", mux))
}