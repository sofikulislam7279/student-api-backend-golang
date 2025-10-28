package server

import (
	"context"
	"fmt"

	"github.com/sofikulislam7279/student-api/internal/storer"
)

type Server struct {
	storer *storer.MySQLStorer
}

func NewServer(storer *storer.MySQLStorer) *Server {
	return &Server{
		storer: storer,
	}
}

func (srv *Server) CreateStudent(ctx context.Context, s *storer.Student) (*storer.Student, error) {
	return srv.storer.CreateStudent(ctx, s)
}

func (srv *Server) GetStudent(ctx context.Context, id int64) (*storer.Student, error) {
	return srv.storer.GetStudent(ctx, id)
}

func (srv *Server) ListStudents(ctx context.Context) ([]storer.Student, error) {
	return srv.storer.ListStudents(ctx)
}

func (srv *Server) UpdateStudent(ctx context.Context, s *storer.Student) (*storer.Student, error) {
	return srv.storer.UpdateStudent(ctx, s)
}

func (srv *Server) DeleteStudent(ctx context.Context, id int64) error {
	return srv.storer.DeleteStudent(ctx, id)
}

func (srv *Server) CreateUser(ctx context.Context, u *storer.User) (*storer.User, error) {
	return srv.storer.CreateUser(ctx, u)
}

// func (srv *Server) GetUserByEmail(ctx context.Context, email string) (*storer.User, error) {
// 	return srv.storer.GetUserByEmail(ctx, email)
// }

func (srv *Server) GetUserByEmail(ctx context.Context, email string) (*storer.User, error) {
	u, err := srv.storer.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email in server layer: %w", err)
	}
	return u, nil
}

func (srv *Server) GetUser(ctx context.Context, id int64) (*storer.User, error) {
	return srv.storer.GetUser(ctx, id)
}

func (srv *Server) ListUsers(ctx context.Context) ([]storer.User, error) {
	return srv.storer.ListUsers(ctx)
}

func (srv *Server) UpdateUser(ctx context.Context, u *storer.User) (*storer.User, error) {
	return srv.storer.UpdateUser(ctx, u)
}

func (srv *Server) DeleteUser(ctx context.Context, id int64) error {
	return srv.storer.DeleteUser(ctx, id)
}

func (srv *Server) CreateSession(ctx context.Context, se *storer.Session) (*storer.Session, error) {
	return srv.storer.CreateSession(ctx, se)
}

func (srv *Server) GetSession(ctx context.Context, id string) (*storer.Session, error) {
	return srv.storer.GetSession(ctx, id)
}

func (srv *Server) RevokeSession(ctx context.Context, id string) error {
	return srv.storer.RevokeSession(ctx, id)
}

func (srv *Server) DeleteSession(ctx context.Context, id string) error {
	return srv.storer.DeleteSession(ctx, id)
}

func (srv *Server) GetStudentByRollNumber(ctx context.Context, rollNumber string) (*storer.Student, error) {
	return srv.storer.GetStudentByRollNumber(ctx, rollNumber)
}
