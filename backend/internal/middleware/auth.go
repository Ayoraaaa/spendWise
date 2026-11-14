package middleware

import (
	"net/http"
	"strings"

	"spendwise/backend/internal/services"

	// Import pgx to identify database query errors.
	"github.com/jackc/pgx/v5"

	// Import errors to compare database errors safely.
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Authenticate checks whether a request has a valid login session.
func Authenticate(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Get the Authorization header from the incoming request.
		authHeader := c.GetHeader("Authorization")

		// Reject the request if the Authorization header is missing.
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization token is required",
			})
			c.Abort()
			return
		}

		// Check whether the Authorization header uses the Bearer format.
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid authorization format",
			})
			c.Abort()
			return
		}

		// Extract the actual session token after "Bearer ".
		sessionToken := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))

		// Reject the request if the token is empty.
		if sessionToken == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Session token is required",
			})
			c.Abort()
			return
		}

		// Hash the session token received from the user.
		tokenHash := services.HashSessionToken(sessionToken)

		// Store the authenticated user's details from the database.
		var user struct {
			ID    string
			Name  string
			Email string
		}

		// Find an active session matching the supplied token hash.
		err := db.QueryRow(
			c.Request.Context(),
			`SELECT users.id, users.name, users.email
			FROM sessions
			JOIN users ON sessions.user_id = users.id
			WHERE sessions.token_hash = $1
			AND sessions.expires_at > NOW()`,
			tokenHash,
		).Scan(
			&user.ID,
			&user.Name,
			&user.Email,
		)

		// Check whether the session was found and is still valid.
		if err != nil {

			// ErrNoRows means the token does not match an active session.
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "Invalid or expired session",
				})
				c.Abort()
				return
			}

			// Any other error indicates an unexpected database problem.
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Could not verify session",
			})
			c.Abort()
			return
		}

		// Store the authenticated user's details in the Gin context.
		// The next handler can retrieve these values without querying the session again.
		c.Set("userID", user.ID)
		c.Set("userName", user.Name)
		c.Set("userEmail", user.Email)

		// Allow the request to continue to the next handler.
		c.Next()
	}
}
