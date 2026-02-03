package db

import (
	"context"
	"fmt"
	"os"

	"project3-employee-crud-fiber/models"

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
func CreateEmployee(emp models.Employee) error {
	_, err := DB.Exec(
		context.Background(),
		"INSERT INTO employees (name, role, salary) VALUES ($1, $2, $3)",
		emp.Name,
		emp.Role,
		emp.Salary,
	)
	return err
}

// READ ALL
func GetAllEmployees() ([]models.Employee, error) {
	rows, err := DB.Query(
		context.Background(),
		"SELECT id, name, role, salary FROM employees",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []models.Employee

	for rows.Next() {
		var emp models.Employee
		err := rows.Scan(&emp.ID, &emp.Name, &emp.Role, &emp.Salary)
		if err != nil {
			return nil, err
		}
		employees = append(employees, emp)
	}

	return employees, nil
}

// READ BY ID
func GetEmployeeByID(id int) (models.Employee, error) {
	var emp models.Employee

	err := DB.QueryRow(
		context.Background(),
		"SELECT id, name, role, salary FROM employees WHERE id=$1",
		id,
	).Scan(&emp.ID, &emp.Name, &emp.Role, &emp.Salary)

	return emp, err
}

// UPDATE
func UpdateEmployee(id int, emp models.Employee) (int64, error) {
	result, err := DB.Exec(
		context.Background(),
		"UPDATE employees SET name=$1, role=$2, salary=$3 WHERE id=$4",
		emp.Name,
		emp.Role,
		emp.Salary,
		id,
	)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected(), nil
}

// DELETE
func DeleteEmployee(id int) (int64, error) {
	result, err := DB.Exec(
		context.Background(),
		"DELETE FROM employees WHERE id=$1",
		id,
	)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected(), nil
}
