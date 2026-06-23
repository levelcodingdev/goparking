package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"strings"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/levelcodingdev/goparking/internal/auth"
	"github.com/levelcodingdev/goparking/internal/config"
	"github.com/levelcodingdev/goparking/internal/database"
	"github.com/levelcodingdev/goparking/internal/users"
	"golang.org/x/term"
)

func main() {
	_ = godotenv.Load()

	email := flag.String(
		"email",
		"",
		"admin email",
	)

	flag.Parse()

	if *email == "" {
		log.Fatal("email is required")
	}

	normalizedEmail := strings.ToLower(
		strings.TrimSpace(*email),
	)

	fmt.Print("Password: ")
	passwordBytes, err := term.ReadPassword(int(syscall.Stdin))

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println()

	fmt.Print("Confirm Password: ")

	confirmBytes, err := term.ReadPassword(
		int(syscall.Stdin),
	)

	if err != nil {
		log.Fatal(err)
	}

	if string(passwordBytes) != string(confirmBytes) {
		log.Fatal("passwords do not match")
	}

	fmt.Println()

	cfg := config.Load()

	ctx := context.Background()

	db, err := database.NewPool(
		ctx,
		cfg.DatabaseURL,
	)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	userRepo := users.NewRepository(
		db,
	)

	existingUser, err := userRepo.FindByEmail(ctx, normalizedEmail)

	if err == nil && existingUser != nil {
		log.Fatal("user already exists")
	}

	passwordHash, err := auth.HashPassword(string(passwordBytes))

	if err != nil {
		log.Fatal(err)
	}

	err = userRepo.Create(
		ctx,
		normalizedEmail,
		passwordHash,
		users.AdminRole,
	)

	if err != nil {
		log.Fatal(err)
	}

	log.Printf("admin user %s created successfully", normalizedEmail)

}
