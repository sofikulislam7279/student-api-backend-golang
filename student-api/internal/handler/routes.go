package handler

import (
	"net/http"
)

func RegisterRoutes(h *handler) *http.ServeMux {
	mux := http.NewServeMux()

	authMiddleware := GetAuthMiddlewareFunc(h.TokenMaker)
	adminMiddleware := GetAdminMiddlewareFunc(h.TokenMaker)

	// Student routes
	mux.Handle("POST /students", adminMiddleware(http.HandlerFunc(h.createStudent)))
	mux.Handle("GET /students", adminMiddleware(http.HandlerFunc(h.listStudents)))
	mux.Handle("GET /students/{id}", authMiddleware(http.HandlerFunc(h.getStudent)))
	mux.Handle("GET /students/roll/{roll_number}", authMiddleware(http.HandlerFunc(h.getStudentByRollNumber))) // New endpoint
	mux.Handle("PATCH /students/{id}", adminMiddleware(http.HandlerFunc(h.updateStudent)))
	mux.Handle("DELETE /students/{id}", adminMiddleware(http.HandlerFunc(h.deleteStudent)))

	// User routes
	mux.Handle("POST /users", http.HandlerFunc(h.createUser)) // No auth required for user creation
	mux.Handle("GET /users", adminMiddleware(http.HandlerFunc(h.listUsers)))
	mux.Handle("PATCH /users/{id}", authMiddleware(http.HandlerFunc(h.updateUser)))
	mux.Handle("DELETE /users/{id}", authMiddleware(http.HandlerFunc(h.deleteUser)))

	// Auth routes
	mux.Handle("POST /login", http.HandlerFunc(h.loginUser))
	mux.Handle("POST /logout", http.HandlerFunc(h.logoutUser))
	mux.Handle("POST /renew", http.HandlerFunc(h.renewAccessToken))
	mux.Handle("POST /revoke/{id}", authMiddleware(http.HandlerFunc(h.revokeSession)))

	return mux
}

func Start(addr string, h *handler) error {
	mux := RegisterRoutes(h)
	return http.ListenAndServe(addr, mux)
}
