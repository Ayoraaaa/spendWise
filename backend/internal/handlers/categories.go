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

// CategoryDB defines the database operations required by category handlers.
type CategoryDB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// CreateCategoryRequest contains the details required to create a category.
type CreateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
	Type string `json:"type" binding:"required"`
}

// UpdateCategoryRequest contains the fields that can be updated.
type UpdateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
}

// GetCategories retrieves system-wide and user-owned categories.
func GetCategories(db CategoryDB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the authenticated user's ID from the middleware.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Retrieve system categories and categories owned by this user.
		rows, err := db.Query(
			c.Request.Context(),
			`SELECT
				id::text,
				name,
				type,
				created_at::text,
				CASE
					WHEN user_id IS NULL THEN 'system'
					ELSE 'personal'
				END AS source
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

		// Prepare an empty slice for the response.
		categories := make([]gin.H, 0)

		// Read each category returned by the database.
		for rows.Next() {
			var id, name, categoryType, createdAt, source string

			if err := rows.Scan(
				&id,
				&name,
				&categoryType,
				&createdAt,
				&source,
			); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Failed to read categories",
				})
				return
			}

			// Include the category source in the response.
			categories = append(categories, gin.H{
				"id":         id,
				"name":       name,
				"type":       categoryType,
				"created_at": createdAt,
				"source":     source,
			})
		}

		// Check for errors while reading rows.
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
		// Get the authenticated user's ID.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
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

		// Clean the category name and type.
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

// UpdateCategory renames a personal category owned by the authenticated user.
func UpdateCategory(db CategoryDB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the authenticated user's ID.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Get the category ID from the URL.
		categoryID := c.Param("id")

		// Read the updated category details.
		var req UpdateCategoryRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid category details",
			})
			return
		}

		// Validate the updated category name.
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" || len(req.Name) > 100 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Category name must contain between 1 and 100 characters",
			})
			return
		}

		// Update only a category belonging to this user.
		var id, name, categoryType, createdAt string

		err := db.QueryRow(
			c.Request.Context(),
			`UPDATE categories
			 SET name = $1
			 WHERE id = $2 AND user_id = $3
			 RETURNING id::text, name, type, created_at::text`,
			req.Name,
			categoryID,
			userID,
		).Scan(&id, &name, &categoryType, &createdAt)

		if err != nil {
			// Handle missing or inaccessible categories.
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "Category not found",
				})
				return
			}

			var pgErr *pgconn.PgError

			// Handle duplicate category names.
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				c.JSON(http.StatusConflict, gin.H{
					"error": "This category already exists",
				})
				return
			}

			// Handle invalid category IDs.
			if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "Invalid category ID",
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to update category",
			})
			return
		}

		// Return the updated category.
		c.JSON(http.StatusOK, gin.H{
			"category": gin.H{
				"id":         id,
				"name":       name,
				"type":       categoryType,
				"created_at": createdAt,
			},
		})
	}
}

// DeleteCategory removes a personal category owned by the authenticated user.
func DeleteCategory(db CategoryDB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the authenticated user's ID.
		userID, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Get the category ID from the URL.
		categoryID := c.Param("id")

		// Delete only categories belonging to this user.
		var deletedID string

		err := db.QueryRow(
			c.Request.Context(),
			`DELETE FROM categories
			 WHERE id = $1 AND user_id = $2
			 RETURNING id::text`,
			categoryID,
			userID,
		).Scan(&deletedID)

		if err != nil {
			// Handle missing or inaccessible categories.
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "Category not found",
				})
				return
			}

			var pgErr *pgconn.PgError

			// Prevent deletion when transactions or budgets reference the category.
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				c.JSON(http.StatusConflict, gin.H{
					"error": "Category is being used by transactions or budgets and cannot be deleted",
				})
				return
			}

			// Handle invalid category IDs.
			if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "Invalid category ID",
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to delete category",
			})
			return
		}

		// Return 204 when deletion succeeds.
		c.Status(http.StatusNoContent)
	}
}
