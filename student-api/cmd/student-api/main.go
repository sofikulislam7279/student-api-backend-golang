package main

import (
	"log"

	"github.com/ianschenck/envflag"
	"github.com/sofikulislam7279/student-api/db"
	"github.com/sofikulislam7279/student-api/internal/handler"
	"github.com/sofikulislam7279/student-api/internal/server"
	"github.com/sofikulislam7279/student-api/internal/storer"
)

const minSecretKeySize = 32

func main() {
	var secretKey = envflag.String("SECRET_KEY", "01234567890123456789012345678901", "JWT secret key")

	if len(*secretKey) < minSecretKeySize {
		log.Fatalf("SECRET_KEY must be at least %d characters", minSecretKeySize)
	}

	db, err := db.NewDatabase()
	if err != nil {
		log.Fatalf("error opening database: %v", err)
	}

	defer db.Close()
	log.Println("successfully connected to database")

	storer := storer.NewMySQLStorer(db.GetDB())
	srv := server.NewServer(storer)
	hdl := handler.NewHandler(srv, *secretKey)

	if err := handler.Start(":8080", hdl); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
