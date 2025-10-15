package requests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"track/models"
)

func Server() {
	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func AddTaskHandlerr(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only post request are supported", http.StatusMethodNotAllowed)
	}

	err := json.NewDecoder(r.Body).Decode(&models.Tasks)
	if err != nil {
		http.Error(w, "Invalid JSON ", http.StatusBadRequest)
	}

	fmt.Println("Task sent succesfully")
}

func GetTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.Tasks)
}
