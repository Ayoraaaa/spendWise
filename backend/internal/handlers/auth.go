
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

// LoginRequest represents the credentials submitted by a user.
type LoginRequest struct {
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

// Login handles login requests from existing SpendWise users.
func Login(db *pgxpool.Pool) gin.HandlerFunc {
    return func(c *gin.Context) {

        // Create a variable to hold the submitted login details.
        var request LoginRequest

        // Validate the incoming JSON request.
        if err := c.ShouldBindJSON(&request); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{
                "error": "Please provide a valid email and password",
            })
            return
        }

        // Normalize the email before searching the database.
        request.Email = strings.ToLower(strings.TrimSpace(request.Email))

        // Store the user's details retrieved from PostgreSQL.
        var user struct {
            ID           string
            Name         string
            Email        string
            PasswordHash string
        }

        // Find the user using their registered email address.
        err := db.QueryRow(
            c.Request.Context(),
            `SELECT id, name, email, password_hash
             FROM users
             WHERE email = $1`,
            request.Email,
        ).Scan(
            &user.ID,
            &user.Name,
            &user.Email,
            &user.PasswordHash,
        )

        // Return a generic error if the account does not exist.
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid email or password",
            })
            return
        }

        // Compare the submitted password with the stored bcrypt hash.
        if err := services.CheckPassword(request.Password, user.PasswordHash); err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid email or password",
            })
            return
        }

		// Generate a secure random session token.
		sessionToken, err := services.GenerateSessionToken()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not create login session",
			})
			return
		}

		// Hash the session token before storing it in PostgreSQL.
		tokenHash := services.HashSessionToken(sessionToken)

		// Set the session expiry to 24 days from now.
		expiresAt := time.Now().Add(24 * 24 * time.Hour)



				// Insert the new session into PostgreSQL.
		_, err = db.Exec(
			c.Request.Context(),
			`INSERT INTO sessions (user_id, token_hash, expires_at)
			VALUES ($1, $2, $3)`,
			user.ID,
			tokenHash,
			expiresAt,
		)

		// Check whether the session was saved successfully.
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not save login session",
			})
			return
		}

        // Return the session token and authenticated user's public details.
		c.JSON(http.StatusOK, gin.H{
			"message": "Login successful",

			// The original token is returned to the client only once.
			"token": sessionToken,

			"expires_at": expiresAt,

			"user": gin.H{
				"id":    user.ID,
				"name":  user.Name,
				"email": user.Email,
			},
		})
	}

}
// Me returns the details of the currently authenticated user.
func Me(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Retrieve the authenticated user's ID from the middleware context.
		userID, exists := c.Get("userID")

		// Stop if the middleware did not provide a user ID.
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User authentication required",
			})
			return
		}

		// Store the user's public details retrieved from PostgreSQL.
		var user struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Email string `json:"email"`
		}

		// Retrieve the user using the ID provided by the middleware.
		err := db.QueryRow(
			c.Request.Context(),
			`SELECT id, name, email
			 FROM users
			 WHERE id = $1`,
			userID,
		).Scan(&user.ID, &user.Name, &user.Email)

		// Handle errors when retrieving the user.
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not retrieve user details",
			})
			return
		}

		// Return the authenticated user's profile.
		c.JSON(http.StatusOK, gin.H{
			"user": user,
		})
	}
}


// Logout handles requests to end the user's current login session.
func Logout(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Read the Authorization header containing the session token.
		authHeader := c.GetHeader("Authorization")

		// Extract the session token after the Bearer prefix.
		sessionToken := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))

		// Hash the token before searching for it in PostgreSQL.
		tokenHash := services.HashSessionToken(sessionToken)

		// Delete the matching session from the database.
		_, err := db.Exec(
			c.Request.Context(),
			`DELETE FROM sessions
			 WHERE token_hash = $1`,
			tokenHash,
		)

		// Return an error if the session could not be deleted.
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not log out",
			})
			return
		}

		// Confirm that the user has successfully logged out.
		c.JSON(http.StatusOK, gin.H{
			"message": "Logout successful",
		})
	}
}


