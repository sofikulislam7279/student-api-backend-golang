package storer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"
)

type MySQLStorer struct {
	db *sqlx.DB
}

func NewMySQLStorer(db *sqlx.DB) *MySQLStorer {
	return &MySQLStorer{db: db}
}

func (ms *MySQLStorer) CreateStudent(ctx context.Context, s *Student) (*Student, error) {
	query := `
		INSERT INTO students (
			name, email, department, roll_number, registration_no,
			session, year, semester, cgpa
		) VALUES (
			:name, :email, :department, :roll_number, :registration_no,
			:session, :year, :semester, :cgpa
		)
	`

	res, err := ms.db.NamedExecContext(ctx, query, s)
	if err != nil {
		return nil, fmt.Errorf("error inserting students: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("error getting last insert ID:%w", err)
	}

	s.ID = id

	return s, nil
}

func (ms *MySQLStorer) GetStudent(ctx context.Context, id int64) (*Student, error) {
	var s Student
	err := ms.db.GetContext(ctx, &s, "SELECT * FROM students WHERE id=?", id)
	if err != nil {
		return nil, fmt.Errorf("error getting student: %w", err)
	}

	return &s, nil
}

func (ms *MySQLStorer) ListStudents(ctx context.Context) ([]Student, error) {
	var students []Student
	err := ms.db.SelectContext(ctx, &students, "SELECT * FROM students")
	if err != nil {
		return nil, fmt.Errorf("error listing students: %w", err)
	}

	return students, nil
}

func (ms *MySQLStorer) UpdateStudent(ctx context.Context, s *Student) (*Student, error) {
	query := `
		UPDATE students
		SET
			name = :name,
			email = :email,
			department = :department,
			roll_number = :roll_number,
			registration_no = :registration_no,
			session = :session,
			year = :year,
			semester = :semester,
			cgpa = :cgpa,
			updated_at = :updated_at
		WHERE id = :id
	`

	_, err := ms.db.NamedExecContext(ctx, query, s)
	if err != nil {
		return nil, fmt.Errorf("error updating product: %w", err)
	}

	return s, nil
}

func (ms *MySQLStorer) DeleteStudent(ctx context.Context, id int64) error {
	_, err := ms.db.ExecContext(ctx, "DELETE FROM students WHERE id=?", id)
	if err != nil {
		return fmt.Errorf("error deleting student: %w", err)
	}

	return nil
}

func (ms *MySQLStorer) CreateUser(ctx context.Context, u *User) (*User, error) {
	query := `
        INSERT INTO users (name, email, password, is_admin)
        VALUES (:name, :email, :password, :is_admin)
    `
	res, err := ms.db.NamedExecContext(ctx, query, u)
	if err != nil {
		return nil, fmt.Errorf("error inserting user: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("error getting last insert ID: %w", err)
	}
	u.ID = id

	return u, nil
}

// func (ms *MySQLStorer) GetUserByEmail(ctx context.Context, email string) (*User, error) {
// 	var u User
// 	err := ms.db.GetContext(ctx, &u, "SELECT * FROM users WHERE email=?", email)
// 	if err != nil {
// 		return nil, fmt.Errorf("error getting user by email: %w", err)
// 	}

// 	return &u, nil
// }

func (ms *MySQLStorer) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	query := "SELECT * FROM users WHERE email = ?"

	err := ms.db.GetContext(ctx, &u, query, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Printf("[INFO] No user found with email: %s", email)
			return nil, fmt.Errorf("user not found")
		}
		log.Printf("[ERROR] Failed to execute query (%s): %v", query, err)
		return nil, fmt.Errorf("error getting user by email: %w", err)
	}

	log.Printf("[DEBUG] User fetched successfully: %+v", u)
	return &u, nil
}

func (ms *MySQLStorer) GetUser(ctx context.Context, id int64) (*User, error) {
	var u User
	err := ms.db.GetContext(ctx, &u, "SELECT * FROM users WHERE id=?", id)
	if err != nil {
		return nil, fmt.Errorf("error getting user by id: %w", err)
	}

	return &u, nil
}

func (ms *MySQLStorer) ListUsers(ctx context.Context) ([]User, error) {
	var users []User
	err := ms.db.SelectContext(ctx, &users, "SELECT * FROM users")
	if err != nil {
		return nil, fmt.Errorf("error listing users: %w", err)
	}

	return users, nil
}

func (ms *MySQLStorer) UpdateUser(ctx context.Context, u *User) (*User, error) {
	query := `
        UPDATE users
        SET
            name = :name,
            email = :email,
            password = :password,
            is_admin = :is_admin,
            updated_at = :updated_at
        WHERE id = :id
    `
	_, err := ms.db.NamedExecContext(ctx, query, u)
	if err != nil {
		return nil, fmt.Errorf("error updating user: %w", err)
	}

	return u, nil
}

func (ms *MySQLStorer) DeleteUser(ctx context.Context, id int64) error {
	_, err := ms.db.ExecContext(ctx, "DELETE FROM users WHERE id=?", id)
	if err != nil {
		return fmt.Errorf("error deleting user: %w", err)
	}

	return nil
}

func (ms *MySQLStorer) CreateSession(ctx context.Context, s *Session) (*Session, error) {
	query := `
    INSERT INTO sessions (id, user_email, refresh_token, is_revoked, expires_at)
    VALUES (:id, :user_email, :refresh_token, :is_revoked, :expires_at)
	`

	_, err := ms.db.NamedExecContext(ctx, query, s)
	if err != nil {
		return nil, fmt.Errorf("error inserting session: %w", err)
	}

	return s, nil
}

func (ms *MySQLStorer) GetSession(ctx context.Context, id string) (*Session, error) {
	var s Session
	err := ms.db.GetContext(ctx, &s, "SELECT * FROM sessions WHERE id=?", id)
	if err != nil {
		return nil, fmt.Errorf("error getting session: %w", err)
	}

	return &s, nil
}

func (ms *MySQLStorer) RevokeSession(ctx context.Context, id string) error {
	_, err := ms.db.NamedExecContext(ctx, "UPDATE sessions SET is_revoked=1 WHERE id=:id", map[string]interface{}{"id": id})
	if err != nil {
		return fmt.Errorf("error revoking session: %w", err)
	}

	return nil
}

func (ms *MySQLStorer) DeleteSession(ctx context.Context, id string) error {
	_, err := ms.db.ExecContext(ctx, "DELETE FROM sessions WHERE id=?", id)
	if err != nil {
		return fmt.Errorf("error deleting session: %w", err)
	}

	return nil
}

func (ms *MySQLStorer) GetStudentByRollNumber(ctx context.Context, rollNumber string) (*Student, error) {
	var s Student
	err := ms.db.GetContext(ctx, &s, "SELECT * FROM students WHERE roll_number=?", rollNumber)
	if err != nil {
		return nil, fmt.Errorf("error getting student by roll number: %w", err)
	}
	return &s, nil
}
