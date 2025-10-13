package handler

import (
	"encoding/json"
	"net/http"
	"myapi/practice/model"
)

// Initialize users as an empty slice to avoid nil
var users = []model.User{} // Explicitly initialize as empty slice

// GetUsers handles GET /users
func GetUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(users); err != nil {
		http.Error(w, "Error encoding users: "+err.Error(), http.StatusInternalServerError)
	}
}

// AddUser handles POST /adduser
func AddUser(w http.ResponseWriter, r *http.Request) {
	var user model.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	users = append(users, user)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"message": "User added successfully!"}); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
	}
}