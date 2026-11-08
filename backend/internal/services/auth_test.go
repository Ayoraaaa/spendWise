package services

import "testing"

// TestHashPassword checks whether a password is converted into a hash.
func TestHashPassword(t *testing.T) {
    password := "SpendWise123"

    // Generate a hash from the original password.
    hashedPassword, err := HashPassword(password)

    // Stop the test if hashing fails.
    if err != nil {
        t.Fatalf("Failed to hash password: %v", err)
    }

    // Make sure the hash is not empty.
    if hashedPassword == "" {
        t.Fatal("Expected a password hash, but got an empty string")
    }

    // Make sure the hash is different from the original password.
    if hashedPassword == password {
        t.Fatal("Password should not be stored as plain text")
    }
}

// TestCheckPassword checks whether password verification works.
func TestCheckPassword(t *testing.T) {
    password := "SpendWise123"

    // First, hash the original password.
    hashedPassword, err := HashPassword(password)
    if err != nil {
        t.Fatalf("Failed to hash password: %v", err)
    }

    // Verify that the correct password matches the hash.
    err = CheckPassword(password, hashedPassword)
    if err != nil {
        t.Fatal("Correct password was rejected")
    }

    // Verify that an incorrect password is rejected.
    err = CheckPassword("WrongPassword123", hashedPassword)
    if err == nil {
        t.Fatal("Incorrect password was accepted")
    }
}