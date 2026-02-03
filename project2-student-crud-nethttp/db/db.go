package db

import (
	"context"
	"fmt"
	"os"
	"project2-student-crud-nethttp/models"

	"github.com/jackc/pgx/v5"
)

var DB *pgx.Conn

func ConnectDB() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		fmt.Println("DATABASE_URL not set")
		return
	}

	conn, err := pgx.Connect(context.Background(), databaseURL)
	if err != nil {
		fmt.Println("DB connection failed:", err)
		return
	}

	DB = conn
	fmt.Println("Database connected")
}

// CREATE
func CreateStudent(student models.Student) error {
	_, err := DB.Exec(
		context.Background(),
		"INSERT INTO students (name, age, course) VALUES ($1, $2, $3)",
		student.Name,
		student.Age,
		student.Course,
	)
	return err
}

// READ
func GetStudentByID(id int) (models.Student, error) {
	var s models.Student
	err := DB.QueryRow(
		context.Background(),
		"SELECT id, name, age, course FROM students WHERE id=$1",
		id,
	).Scan(&s.ID, &s.Name, &s.Age, &s.Course)
	return s, err
}

func GetAllStudents() ([]models.Student, error) {
	rows, err := DB.Query(
		context.Background(),
		"SELECT id, name, age, course FROM students",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.Student

	for rows.Next() {
		var s models.Student
		err := rows.Scan(&s.ID, &s.Name, &s.Age, &s.Course)
		if err != nil {
			return nil, err
		}
		students = append(students, s)
	}

	return students, nil
}

// UPDATE
func UpdateStudent(id int, student models.Student) (int64, error) {
	result, err := DB.Exec(
		context.Background(),
		"UPDATE students SET name=$1, age=$2, course=$3 WHERE id=$4",
		student.Name,
		student.Age,
		student.Course,
		id,
	)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected(), nil
}

// DELETE
func DeleteStudent(id int) (int64, error) {
	result, err := DB.Exec(
		context.Background(),
		"DELETE FROM students WHERE id=$1",
		id,
	)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected(), nil
}
