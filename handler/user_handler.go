// 
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"myapi/practice/model"
)

// Initialize users as an empty slice to avoid nil
var users = []model.User{}
var nextID = 1 // Simple ID counter for assigning IDs

// GetUsers handles GET /users
func GetUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(users); err != nil {
		http.Error(w, "Error encoding users: "+err.Error(), http.StatusInternalServerError)
	}
}

// GetUser handles GET /users/{id}
func GetUser(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL (e.g., /users/1)
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Find user
	for _, user := range users {
		if user.ID == id {
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(user); err != nil {
				http.Error(w, "Error encoding user: "+err.Error(), http.StatusInternalServerError)
			}
			return
		}
	}
	http.Error(w, "User not found", http.StatusNotFound)
}

// AddUser handles POST /adduser
func AddUser(w http.ResponseWriter, r *http.Request) {
	var user model.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Assign ID
	user.ID = nextID
	nextID++
	users = append(users, user)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(map[string]string{"message": "User added successfully!", "id": strconv.Itoa(user.ID)}); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
	}
}

// UpdateUser handles PUT /updateuser
func UpdateUser(w http.ResponseWriter, r *http.Request) {
	var updatedUser model.User
	if err := json.NewDecoder(r.Body).Decode(&updatedUser); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for i, u := range users {
		if u.ID == updatedUser.ID {
			users[i] = updatedUser
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"message": "User updated successfully!"})
			return
		}
	}

	http.Error(w, "User not found", http.StatusNotFound)
}


// DeleteUser handles DELETE /users/{id}
func DeleteUser(w http.ResponseWriter, r *http.Request) {
    // Extract ID from URL path (e.g., /users/1)
    idStr := strings.TrimPrefix(r.URL.Path, "/users/")
    id, err := strconv.Atoi(idStr)
    if err != nil || id < 1 {
        http.Error(w, "Invalid user ID", http.StatusBadRequest)
        return
    }

    // Find and delete the user
    for i, user := range users {
        if user.ID == id {
            users = append(users[:i], users[i+1:]...) // remove user
            w.Header().Set("Content-Type", "application/json")
            json.NewEncoder(w).Encode(map[string]string{"message": "User deleted successfully!"})
            return
        }
    }

    http.Error(w, "User not found", http.StatusNotFound)
}


	