package main

import (
	"log"
	"net/http"
	"os"

	"spendwise/backend/internal/database"
	"spendwise/backend/internal/handlers"
	"spendwise/backend/internal/middleware"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

func main() {

	// Connect to PostgreSQL
	db, err := database.ConnectDB()
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	log.Println("Successfully connected to Neon PostgreSQL!")

	// Create Gin router
	router := gin.Default()

	// Read the deployed frontend URL from the environment.
	frontendURL := os.Getenv("FRONTEND_URL")

	// Always allow the local frontend during development.
	allowedOrigins := []string{"http://localhost:3000"}

	// Add the deployed Vercel frontend URL when configured.
	if frontendURL != "" {
		allowedOrigins = append(allowedOrigins, frontendURL)
	}

	// Configure CORS for local and deployed frontend requests.
	router.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
	}))
	
	// Create a route group for authentication endpoints.
	authRoutes := router.Group("/api/auth")

	// Connect the registration endpoint to the Register handler.
	authRoutes.POST("/register", handlers.Register(db))
	//Connect the login endpoint to the Login handler.
	authRoutes.POST("/login", handlers.Login(db))
	// Connect the logout endpoint to the Logout handler.
	authRoutes.GET("/me", middleware.Authenticate(db), handlers.Me(db))
	// Connect the logout endpoint to the Logout handler.
	authRoutes.POST("/logout", middleware.Authenticate(db), handlers.Logout(db))
	// Create a route group for account management endpoints.
	accountRoutes := router.Group("/api/accounts")

	// Require authentication for all account endpoints.
	accountRoutes.Use(middleware.Authenticate(db))

	// Retrieve all accounts belonging to the authenticated user.
	accountRoutes.GET("", handlers.GetAccounts(db))

	// Create a new account for the authenticated user.
	accountRoutes.POST("", handlers.CreateAccount(db))

	// Retrieve one account belonging to the authenticated user.
	accountRoutes.GET("/:id", handlers.GetAccountByID(db))

	// Update an account belonging to the authenticated user.
	accountRoutes.PUT("/:id", handlers.UpdateAccount(db))

	// Delete an account belonging to the authenticated user.
	accountRoutes.DELETE("/:id", handlers.DeleteAccount(db))

	// Create a route group for transaction management endpoints.
	transactionRoutes := router.Group("/api/transactions")

	// Require authentication for all transaction endpoints.
	transactionRoutes.Use(middleware.Authenticate(db))

	// Retrieve all transactions belonging to the authenticated user.
	transactionRoutes.GET("", handlers.GetTransactions(db))

	// Create a new transaction for the authenticated user.
	transactionRoutes.POST("", handlers.CreateTransaction(db))

	// Retrieve one transaction belonging to the authenticated user.
	transactionRoutes.GET("/:id", handlers.GetTransactionByID(db))

	// Update a transaction belonging to the authenticated user.
	transactionRoutes.PUT("/:id", handlers.UpdateTransaction(db))

	// Delete a transaction belonging to the authenticated user.
	transactionRoutes.DELETE("/:id", handlers.DeleteTransaction(db))

	// Create the category management route group.
	categoryRoutes := router.Group("/api/categories")

	// Require authentication for category operations.
	categoryRoutes.Use(middleware.Authenticate(db))

	// Retrieve available system-wide and user-owned categories.
	categoryRoutes.GET("", handlers.GetCategories(db))

	// Create a category owned by the authenticated user.
	categoryRoutes.POST("", handlers.CreateCategory(db))

	// Update a category owned by the authenticated user.
	categoryRoutes.PUT("/:id", handlers.UpdateCategory(db))

	// Delete a category owned by the authenticated user.
	categoryRoutes.DELETE("/:id", handlers.DeleteCategory(db))

	// Create the dashboard route group.
	dashboardRoutes := router.Group("/api/dashboard")

	// Require authentication to access dashboard information.
	dashboardRoutes.Use(middleware.Authenticate(db))

	// Retrieve all dashboard information for the authenticated user.
	dashboardRoutes.GET("", handlers.GetDashboard(db))

	// Create the budget management route group.
	budgetRoutes := router.Group("/api/budgets")

	// Require authentication for all budget endpoints.
	budgetRoutes.Use(middleware.Authenticate(db))

	// Retrieve all budgets belonging to the authenticated user.
	budgetRoutes.GET("", handlers.GetBudgets(db))

	// Create a new budget for the authenticated user.
	budgetRoutes.POST("", handlers.CreateBudget(db))

	// Retrieve one budget belonging to the authenticated user.
	budgetRoutes.GET("/:id", handlers.GetBudgetByID(db))

	// Update a budget belonging to the authenticated user.
	budgetRoutes.PUT("/:id", handlers.UpdateBudget(db))

	// Delete a budget belonging to the authenticated user.
	budgetRoutes.DELETE("/:id", handlers.DeleteBudget(db))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "SpendWise API is running!",
		})
	})

	router.GET("/health/db", func(c *gin.Context) {

		// Check database connectivity
		err := db.Ping(c.Request.Context())

		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":  "error",
				"message": "Database connection failed",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "Database connection is healthy!",
		})
	})

	// Read the port assigned by Render.
	port := os.Getenv("PORT")

	// Use port 8080 when running locally.
	if port == "" {
		port = "8080"
	}

	// Start the API server on the configured port.
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}

}
