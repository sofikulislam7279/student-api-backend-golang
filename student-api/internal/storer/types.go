package storer

import "time"

type Student struct {
	ID             int64      `json:"id" db:"id"`
	Name           string     `json:"name" db:"name"`
	Email          string     `json:"email" db:"email"`
	Department     string     `json:"department" db:"department"`
	RollNumber     string     `json:"roll_number" db:"roll_number"`
	RegistrationNo string     `json:"registration_no" db:"registration_no"`
	Session        string     `json:"session" db:"session"`
	Year           int64      `json:"year" db:"year"`
	Semester       int64      `json:"semester" db:"semester"`
	CGPA           float64    `json:"cgpa" db:"cgpa"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at" db:"updated_at"`
}

type User struct {
	ID        int64      `db:"id"`
	Name      string     `db:"name"`
	Email     string     `db:"email"`
	Password  string     `db:"password"`
	IsAdmin   bool       `db:"is_admin"`
	StudentID *int64     `db:"student_id"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt *time.Time `db:"updated_at"`
}

type Session struct {
	ID           string    `db:"id"`
	UserEmail    string    `db:"user_email"`
	RefreshToken string    `db:"refresh_token"`
	IsRevoked    bool      `db:"is_revoked"`
	CreatedAt    time.Time `db:"created_at"`
	ExpiresAt    time.Time `db:"expires_at"`
}
