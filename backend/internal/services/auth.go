package services

import (
	"crypto/rand" // Generates secure random bytes.
    "crypto/sha256" // Creates a SHA-256 hash.
    "encoding/hex" // Converts the hash into a readable string.
	"golang.org/x/crypto/bcrypt"

)

// HashPassword converts a plain-text password into a secure hash.
func HashPassword(password string) (string, error) {
    hashedPassword, err := bcrypt.GenerateFromPassword(
        []byte(password),
        bcrypt.DefaultCost,
    )

    if err != nil {
        return "", err
    }

    return string(hashedPassword), nil
}

// CheckPassword compares a password with its stored hash.
func CheckPassword(password string, hashedPassword string) error {
    return bcrypt.CompareHashAndPassword(
        []byte(hashedPassword),
        []byte(password),
    )
}

// GenerateSessionToken creates a secure random token for a user session.
func GenerateSessionToken() (string, error) {
    // Create a 32-byte array to hold random data.
    randomBytes := make([]byte, 32)

    // Fill the array with cryptographically secure random bytes.
    if _, err := rand.Read(randomBytes); err != nil {
        return "", err
    }

    // Convert the random bytes into a hexadecimal string.
    return hex.EncodeToString(randomBytes), nil
}

// HashSessionToken converts a session token into a SHA-256 hash.
func HashSessionToken(token string) string {
    // Generate the SHA-256 hash of the original token.
    hash := sha256.Sum256([]byte(token))

    // Return the hash as a hexadecimal string.
    return hex.EncodeToString(hash[:])
}