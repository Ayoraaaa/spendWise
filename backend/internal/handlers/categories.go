package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// CategoryDB defines the database operation required by the category handler.
type CategoryDB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// CreateCategoryRequest defines the data required to create a category.
type CreateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
	Type string `json:"type" binding:"required"`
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

// CreateCategory creates a personal category for the authenticated user.
func CreateCategory(db CategoryDB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the authenticated user's ID from the middleware.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized",
			})
			return
		}

		// Read the category details from the request body.
		var req CreateCategoryRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid category details",
			})
			return
		}

		// Remove unnecessary spaces from the category name and type.
		req.Name = strings.TrimSpace(req.Name)
		req.Type = strings.ToLower(strings.TrimSpace(req.Type))

		// Validate the category name.
		if req.Name == "" || len(req.Name) > 100 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Category name must contain between 1 and 100 characters",
			})
			return
		}

		// Only income and expense categories are supported.
		if req.Type != "income" && req.Type != "expense" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Category type must be income or expense",
			})
			return
		}

		// Insert the category and retrieve its generated details.
		var id, name, categoryType, createdAt string

		err := db.QueryRow(
			c.Request.Context(),
			`INSERT INTO categories (user_id, name, type)
			VALUES ($1, $2, $3)
			RETURNING id::text, name, type, created_at::text`,
			userID,
			req.Name,
			req.Type,
		).Scan(&id, &name, &categoryType, &createdAt)

		if err != nil {
			// Handle duplicate categories.
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				c.JSON(http.StatusConflict, gin.H{
					"error": "This category already exists",
				})
				return
			}

			// Handle invalid database values.
			if errors.As(err, &pgErr) &&
				(pgErr.Code == "23502" || pgErr.Code == "23514") {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "Invalid category details",
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to create category",
			})
			return
		}

		// Return the newly created category.
		c.JSON(http.StatusCreated, gin.H{
			"category": gin.H{
				"id":         id,
				"name":       name,
				"type":       categoryType,
				"created_at": createdAt,
			},
		})
	}
}
