package handler

import "time"

type StudentReq struct {
	Name           string  `json:"name"`
	Email          string  `json:"email"`
	Department     string  `json:"department"`
	RollNumber     string  `json:"roll_number"`
	RegistrationNo string  `json:"registration_no"`
	Session        string  `json:"session"`
	Year           int64   `json:"year"`
	Semester       int64   `json:"semester"`
	CGPA           float64 `json:"cgpa"`
}

type StudentRes struct {
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	Email          string     `json:"email"`
	Department     string     `json:"department"`
	RollNumber     string     `json:"roll_number"`
	RegistrationNo string     `json:"registration_no"`
	Session        string     `json:"session"`
	Year           int64      `json:"year"`
	Semester       int64      `json:"semester"`
	CGPA           float64    `json:"cgpa"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at"`
}

type UserReq struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	IsAdmin   bool   `json:"is_admin"`
	StudentID int64  `json:"student_id"`
}

type UserRes struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	IsAdmin   bool       `json:"is_admin"`
	StudentID int64      `json:"student_id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type ListUserRes struct {
	Users []UserRes `json:"users"`
}

type LoginUserReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginUserRes struct {
	SessionID             string    `json:"session_id"`
	AccessToken           string    `json:"access_token"`
	RefreshToken          string    `json:"refresh_token"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
	User                  UserRes   `json:"user"`
}

type RenewAccessTokenReq struct {
	RefreshToken string `json:"refresh_token"`
}

type RenewAccessTokenRes struct {
	AccessToken          string    `json:"access_token"`
	AccessTokenExpiresAt time.Time `json:"access_token_expires_at"`
}
