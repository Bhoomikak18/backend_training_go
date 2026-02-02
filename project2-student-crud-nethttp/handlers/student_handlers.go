package handlers

import (
	"encoding/json"
	"net/http"
	"project2-student-crud-nethttp/db"
	"project2-student-crud-nethttp/models"
	"strconv"
)

func StudentHandler(w http.ResponseWriter, r *http.Request) {

	// GET
	if r.Method == http.MethodGet {

		idStr := r.URL.Query().Get("id")

		//  GET particular student
		if idStr != "" {
			id, err := strconv.Atoi(idStr)
			if err != nil {
				http.Error(w, "Invalid student ID", http.StatusBadRequest)
				return
			}

			student, err := db.GetStudentByID(id)
			if err != nil {
				http.Error(w, "Student not found", http.StatusNotFound)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(student)
			return
		}

		//  GET all students
		students, err := db.GetAllStudents()
		if err != nil {
			http.Error(w, "Failed to fetch students", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(students)
		return
	}

	// CREATE
	if r.Method == http.MethodPost {
		var student models.Student

		err := json.NewDecoder(r.Body).Decode(&student)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		err = db.CreateStudent(student)
		if err != nil {
			http.Error(w, "Failed to save student", http.StatusInternalServerError)
			return
		}

		w.Write([]byte("Student saved successfully"))
		return
	}

	// UPDATE
	if r.Method == http.MethodPut {

		idStr := r.URL.Query().Get("id")
		if idStr == "" {
			http.Error(w, "ID is required", http.StatusBadRequest)
			return
		}

		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Invalid student ID", http.StatusBadRequest)
			return
		}

		var student models.Student
		err = json.NewDecoder(r.Body).Decode(&student)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		rows, err := db.UpdateStudent(id, student)
		if err != nil {
			http.Error(w, "Failed to update student", http.StatusInternalServerError)
			return
		}

		if rows == 0 {
			http.Error(w, "Student not found", http.StatusNotFound)
			return
		}

		w.Write([]byte("Student updated successfully"))
		return
	}

	// DELETE
	if r.Method == http.MethodDelete {

		idStr := r.URL.Query().Get("id")
		if idStr == "" {
			http.Error(w, "ID is required", http.StatusBadRequest)
			return
		}

		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Invalid student ID", http.StatusBadRequest)
			return
		}

		rows, err := db.DeleteStudent(id)
		if err != nil {
			http.Error(w, "Failed to delete student", http.StatusInternalServerError)
			return
		}

		if rows == 0 {
			http.Error(w, "Student not found", http.StatusNotFound)
			return
		}

		w.Write([]byte("Student deleted successfully"))
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}
