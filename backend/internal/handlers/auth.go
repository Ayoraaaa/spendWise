
package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"spendwise/backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RegisterRequest represents the information sent by the frontend.
type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Register handles requests to create a new SpendWise user.
func Register(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Create a variable to hold the incoming JSON data.
		var request RegisterRequest

		// Read and validate the JSON request body.
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Please provide a valid name, email and password",
			})
			return
		}

		// Remove unnecessary spaces from the name and email.
		request.Name = strings.TrimSpace(request.Name)
		request.Email = strings.ToLower(strings.TrimSpace(request.Email))

		// Make sure the name is not empty after trimming spaces.
		if request.Name == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Name cannot be empty",
			})
			return
		}

		// Require a password with at least 8 characters.
		if len(request.Password) < 8 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Password must contain at least 8 characters",
			})
			return
		}

		// Hash the password before storing it in the database.
		hashedPassword, err := services.HashPassword(request.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not secure the password",
			})
			return
		}

		// Insert the new user and return their public details.
		var user struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			Email     string `json:"email"`
			CreatedAt time.Time `json:"created_at"`
		}

		err = db.QueryRow(
			c.Request.Context(),
			`INSERT INTO users (name, email, password_hash)
			 VALUES ($1, $2, $3)
			 RETURNING id, name, email, created_at`,
			request.Name,
			request.Email,
			hashedPassword,
		).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)

		// Check whether the database operation failed.
			if err != nil {

				// Print the actual error in the backend terminal for debugging.
				log.Printf("Registration database error: %v", err)

				var pgErr *pgconn.PgError

				// Check whether the error is caused by an existing email.
				if errors.As(err, &pgErr) && pgErr.Code == "23505" {
					c.JSON(http.StatusConflict, gin.H{
						"error": "An account with this email already exists",
					})
					return
				}

				// Return a generic error without exposing database details.
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Could not create user",
				})
				return
			}

		// Return the new user's details without exposing the password hash.
		c.JSON(http.StatusCreated, gin.H{
			"message": "User registered successfully",
			"user":    user,
		})
	}
}
