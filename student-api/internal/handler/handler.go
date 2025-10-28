package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/sofikulislam7279/student-api/internal/server"
	"github.com/sofikulislam7279/student-api/internal/storer"
	"github.com/sofikulislam7279/student-api/token"
	"github.com/sofikulislam7279/student-api/util"
)

type handler struct {
	ctx        context.Context
	server     *server.Server
	TokenMaker *token.JWTMaker
}

func NewHandler(server *server.Server, secretKey string) *handler {
	return &handler{
		ctx:        context.Background(),
		server:     server,
		TokenMaker: token.NewJWTMaker(secretKey),
	}
}

// Create a new student
func (h *handler) createStudent(w http.ResponseWriter, r *http.Request) {
	var s StudentReq
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, "error decoding request body", http.StatusBadRequest)
		return
	}

	student, err := h.server.CreateStudent(h.ctx, toStorerStudent(s))
	if err != nil {
		http.Error(w, "error creating student", http.StatusInternalServerError)
		return
	}

	res := toStudentRes(student)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(res)
}

// Get student by ID
func (h *handler) getStudent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	i, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		http.Error(w, "error parsing ID", http.StatusBadRequest)
		return
	}

	student, err := h.server.GetStudent(h.ctx, i)
	if err != nil {
		http.Error(w, "error getting student", http.StatusInternalServerError)
		return
	}

	res := toStudentRes(student)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

// List all students
func (h *handler) listStudents(w http.ResponseWriter, r *http.Request) {
	students, err := h.server.ListStudents(h.ctx)
	if err != nil {
		http.Error(w, "error listing students", http.StatusInternalServerError)
		return
	}

	var res []StudentRes
	for _, s := range students {
		res = append(res, toStudentRes(&s))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (h *handler) getStudentByRollNumber(w http.ResponseWriter, r *http.Request) {
	// Extract roll_number from the path
	rollNumber := r.PathValue("roll_number")
	if rollNumber == "" {
		http.Error(w, "missing roll number", http.StatusBadRequest)
		return
	}

	// Get claims from context (set by auth middleware)
	claims, ok := r.Context().Value(authKey{}).(*token.UserClaims)
	if !ok {
		http.Error(w, "unauthorized: missing claims", http.StatusUnauthorized)
		return
	}

	// Get the student by roll number
	student, err := h.server.GetStudentByRollNumber(h.ctx, rollNumber)
	if err != nil {
		http.Error(w, "student not found", http.StatusNotFound)
		return
	}

	// Fetch user info using email from token claims
	user, err := h.server.GetUserByEmail(h.ctx, claims.Email)
	if err != nil {
		http.Error(w, "error verifying user", http.StatusInternalServerError)
		return
	}

	// Access control: Allow only if admin or the student's own record
	if !claims.IsAdmin && *user.StudentID != student.ID {
		http.Error(w, "forbidden: cannot access another student's record", http.StatusForbidden)
		return
	}

	// Return the student record
	res := toStudentRes(student)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

// Update student by ID
func (h *handler) updateStudent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	i, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		http.Error(w, "error parsing ID", http.StatusBadRequest)
		return
	}

	var s StudentReq
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, "error decoding request body", http.StatusBadRequest)
		return
	}

	student, err := h.server.GetStudent(h.ctx, i)
	if err != nil {
		http.Error(w, "error getting student", http.StatusInternalServerError)
		return
	}

	patchStudentReq(student, s)

	updated, err := h.server.UpdateStudent(h.ctx, student)
	if err != nil {
		http.Error(w, "error updating student", http.StatusInternalServerError)
		return
	}

	res := toStudentRes(updated)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

// Delete student by ID
func (h *handler) deleteStudent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	i, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		http.Error(w, "error parsing ID", http.StatusBadRequest)
		return
	}

	if err := h.server.DeleteStudent(h.ctx, i); err != nil {
		http.Error(w, "error deleting student", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Convert request to storer.Student
func toStorerStudent(s StudentReq) *storer.Student {
	return &storer.Student{
		Name:           s.Name,
		Email:          s.Email,
		Department:     s.Department,
		RollNumber:     s.RollNumber,
		RegistrationNo: s.RegistrationNo,
		Session:        s.Session,
		Year:           s.Year,
		Semester:       s.Semester,
		CGPA:           s.CGPA,
	}
}

// Convert storer.Student to response
func toStudentRes(s *storer.Student) StudentRes {
	return StudentRes{
		ID:             s.ID,
		Name:           s.Name,
		Email:          s.Email,
		Department:     s.Department,
		RollNumber:     s.RollNumber,
		RegistrationNo: s.RegistrationNo,
		Session:        s.Session,
		Year:           s.Year,
		Semester:       s.Semester,
		CGPA:           s.CGPA,
		CreatedAt:      s.CreatedAt,
		UpdatedAt:      s.UpdatedAt,
	}
}

// Patch non-empty fields
func patchStudentReq(student *storer.Student, s StudentReq) {
	if s.Name != "" {
		student.Name = s.Name
	}
	if s.Email != "" {
		student.Email = s.Email
	}
	if s.Department != "" {
		student.Department = s.Department
	}
	if s.RollNumber != "" {
		student.RollNumber = s.RollNumber
	}
	if s.RegistrationNo != "" {
		student.RegistrationNo = s.RegistrationNo
	}
	if s.Session != "" {
		student.Session = s.Session
	}
	if s.Year != 0 {
		student.Year = s.Year
	}
	if s.Semester != 0 {
		student.Semester = s.Semester
	}
	if s.CGPA != 0 {
		student.CGPA = s.CGPA
	}

	student.UpdatedAt = toTimePtr(time.Now())
}

// Helper to get pointer to time
func toTimePtr(t time.Time) *time.Time {
	return &t
}

func (h *handler) createUser(w http.ResponseWriter, r *http.Request) {
	var u UserReq
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		log.Printf("error decoding request body: %v", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// Validate student_id if provided
	if u.StudentID != 0 {
		_, err := h.server.GetStudent(h.ctx, u.StudentID)
		if err != nil {
			log.Printf("invalid student_id: %v", err)
			http.Error(w, fmt.Sprintf("invalid student_id: %v", err), http.StatusBadRequest)
			return
		}
	}

	// Hash password
	hashed, err := util.HashPassword(u.Password)
	if err != nil {
		log.Printf("error hashing password: %v", err)
		http.Error(w, "error hashing password", http.StatusInternalServerError)
		return
	}

	u.Password = hashed
	created, err := h.server.CreateUser(h.ctx, toStorerUser(u))
	if err != nil {
		log.Printf("createUser DB error: %v", err)
		http.Error(w, fmt.Sprintf("error creating user: %v", err), http.StatusInternalServerError)
		return
	}

	res := toUserRes(created)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(res)
}

func toStorerUser(u UserReq) *storer.User {
	var studentID *int64
	if u.StudentID != 0 {
		studentID = &u.StudentID
	}

	user := &storer.User{
		Name:      u.Name,
		Email:     u.Email,
		Password:  u.Password,
		IsAdmin:   u.IsAdmin,
		StudentID: studentID,
	}
	return user
}

func toUserRes(u *storer.User) UserRes {
	var studentID int64
	if u.StudentID != nil {
		studentID = *u.StudentID
	}

	return UserRes{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		IsAdmin:   u.IsAdmin,
		StudentID: studentID,
	}
}

func (h *handler) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.server.ListUsers(h.ctx)
	if err != nil {
		http.Error(w, "error listing users", http.StatusInternalServerError)
		return
	}

	var res ListUserRes
	for _, u := range users {
		res.Users = append(res.Users, toUserRes(&u))
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *handler) updateUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	i, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		http.Error(w, "error parsing ID", http.StatusBadRequest)
		return
	}
	var u UserReq
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "error decoding request body", http.StatusBadRequest)
		return
	}
	user, err := h.server.GetUser(h.ctx, i)
	if err != nil {
		http.Error(w, "error getting user", http.StatusInternalServerError)
		return
	}
	patchUserReq(user, u)
	updated, err := h.server.UpdateUser(h.ctx, user)
	if err != nil {
		http.Error(w, "error updating user", http.StatusInternalServerError)
		return
	}
	res := toUserRes(updated)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func patchUserReq(user *storer.User, u UserReq) error {
	if u.Name != "" {
		user.Name = u.Name
	}
	if u.Email != "" {
		user.Email = u.Email
	}
	if u.Password != "" {
		hashed, err := util.HashPassword(u.Password)
		if err != nil {
			return fmt.Errorf("error hashing password: %w", err)
		}
		user.Password = hashed
	}
	if u.IsAdmin {
		user.IsAdmin = u.IsAdmin
	}
	user.UpdatedAt = toTimePtr(time.Now())
	return nil
}

func (h *handler) deleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	i, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		http.Error(w, "error parsing ID", http.StatusBadRequest)
		return
	}

	if err := h.server.DeleteUser(h.ctx, i); err != nil {
		http.Error(w, "error deleting user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) loginUser(w http.ResponseWriter, r *http.Request) {
	var u LoginUserReq
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "error decoding request body", http.StatusBadRequest)
		return
	}

	gu, err := h.server.GetUserByEmail(h.ctx, u.Email)
	if err != nil {
		http.Error(w, "error getting user", http.StatusInternalServerError)
		return
	}

	err = util.CheckPassword(u.Password, gu.Password)
	if err != nil {
		http.Error(w, "wrong password", http.StatusUnauthorized)
		return
	}

	// create a json web token (JWT) and return it as response
	accessToken, accessClaims, err := h.TokenMaker.CreateToken(gu.ID, gu.Email, gu.IsAdmin, 15*time.Minute)
	if err != nil {
		http.Error(w, "error creating token", http.StatusInternalServerError)
		return
	}

	refreshToken, refreshClaims, err := h.TokenMaker.CreateToken(gu.ID, gu.Email, gu.IsAdmin, 24*time.Hour)
	if err != nil {
		http.Error(w, "error creating token", http.StatusInternalServerError)
		return
	}

	session, err := h.server.CreateSession(h.ctx, &storer.Session{
		ID:           refreshClaims.RegisteredClaims.ID,
		UserEmail:    gu.Email,
		RefreshToken: refreshToken,
		IsRevoked:    false,
		ExpiresAt:    refreshClaims.RegisteredClaims.ExpiresAt.Time,
	})

	if err != nil {
		http.Error(w, "error creating session", http.StatusInternalServerError)
		return
	}

	res := LoginUserRes{
		SessionID:             session.ID,
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresAt:  accessClaims.RegisteredClaims.ExpiresAt.Time,
		RefreshTokenExpiresAt: refreshClaims.RegisteredClaims.ExpiresAt.Time,
		User:                  toUserRes(gu),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (h *handler) logoutUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "missing session ID", http.StatusBadRequest)
		return
	}

	err := h.server.DeleteSession(h.ctx, id)
	if err != nil {
		http.Error(w, "error deleting session", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) renewAccessToken(w http.ResponseWriter, r *http.Request) {
	var req RenewAccessTokenReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "error decoding request body", http.StatusBadRequest)
		return
	}

	refreshClaims, err := h.TokenMaker.VerifyToken(req.RefreshToken)
	if err != nil {
		http.Error(w, "error verifying token", http.StatusUnauthorized)
		return
	}

	session, err := h.server.GetSession(h.ctx, refreshClaims.RegisteredClaims.ID)
	if err != nil {
		http.Error(w, "error getting session", http.StatusInternalServerError)
		return
	}

	if session.IsRevoked {
		http.Error(w, "session revoked", http.StatusUnauthorized)
		return
	}

	if session.UserEmail != refreshClaims.Email {
		http.Error(w, "invalid session", http.StatusUnauthorized)
		return
	}

	accessToken, accessClaims, err := h.TokenMaker.CreateToken(refreshClaims.ID, refreshClaims.Email, refreshClaims.IsAdmin, 15*time.Minute)
	if err != nil {
		http.Error(w, "error creating token", http.StatusInternalServerError)
		return
	}

	res := RenewAccessTokenRes{
		AccessToken:          accessToken,
		AccessTokenExpiresAt: accessClaims.RegisteredClaims.ExpiresAt.Time,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (h *handler) revokeSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "missing session ID", http.StatusBadRequest)
		return
	}

	err := h.server.RevokeSession(h.ctx, id)
	if err != nil {
		http.Error(w, "error revoking session", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
