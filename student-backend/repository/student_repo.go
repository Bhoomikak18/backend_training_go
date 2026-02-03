package repository

import (
	"context"
	"errors"

	"student-backend/config"
)

// GetStudentMarks calls PostgreSQL FUNCTION get_student_marks
func GetStudentMarks(studentID string) (int, error) {

	var marks int

	err := config.DB.QueryRow(
		context.Background(),
		"SELECT get_student_marks($1)",
		studentID,
	).Scan(&marks)

	if err != nil {
		return 0, errors.New("failed to fetch student marks")
	}

	return marks, nil
}

// UpdateStudentMarks calls PostgreSQL PROCEDURE update_student_marks
func UpdateStudentMarks(studentID string, newMarks int) error {

	_, err := config.DB.Exec(
		context.Background(),
		"CALL update_student_marks($1, $2)",
		studentID,
		newMarks,
	)

	if err != nil {
		return errors.New("failed to update student marks")
	}

	return nil
}
