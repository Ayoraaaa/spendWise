package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// CategoryDB defines the database operation required by the category handler.
type CategoryDB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// GetCategories retrieves system-wide and user-owned categories.
func GetCategories(db CategoryDB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the authenticated user's ID from the middleware.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized",
			})
			return
		}

		// Retrieve system categories and categories owned by this user.
		rows, err := db.Query(
			c.Request.Context(),
			`SELECT
				id::text,
				name,
				type,
				created_at::text
			FROM categories
			WHERE user_id IS NULL OR user_id = $1
			ORDER BY type, name`,
			userID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to retrieve categories",
			})
			return
		}
		defer rows.Close()

		// Prepare an empty slice so an empty result returns [] instead of null.
		categories := make([]gin.H, 0)

		// Read each category returned by the database.
		for rows.Next() {
			var id, name, categoryType, createdAt string

			if err := rows.Scan(
				&id,
				&name,
				&categoryType,
				&createdAt,
			); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Failed to read categories",
				})
				return
			}

			// Add the category to the response.
			categories = append(categories, gin.H{
				"id":         id,
				"name":       name,
				"type":       categoryType,
				"created_at": createdAt,
			})
		}

		// Check whether an error occurred while reading the rows.
		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to retrieve categories",
			})
			return
		}

		// Return all accessible categories.
		c.JSON(http.StatusOK, gin.H{
			"categories": categories,
		})
	}
}
