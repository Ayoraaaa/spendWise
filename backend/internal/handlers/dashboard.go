package handlers

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// DashboardDB defines the database operations needed by the dashboard.
type DashboardDB interface {
	// Query retrieves multiple records from the database.
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)

	// QueryRow retrieves a single result from the database.
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// DashboardSummary stores the main financial figures.
type DashboardSummary struct {
	TotalBalance   string `json:"total_balance"`
	MonthlyIncome  string `json:"monthly_income"`
	MonthlyExpense string `json:"monthly_expense"`
}

// MonthlyOverview stores income and expenses for one month.
type MonthlyOverview struct {
	Month   string `json:"month"`
	Income  string `json:"income"`
	Expense string `json:"expense"`
}

// CategoryExpense stores spending information for one category.
type CategoryExpense struct {
	CategoryID   string `json:"category_id"`
	CategoryName string `json:"category_name"`
	Spent        string `json:"spent"`
	Budget       string `json:"budget"`
}

// RecentTransaction stores a transaction with its related names.
type RecentTransaction struct {
	ID              string `json:"id"`
	Description     string `json:"description"`
	CategoryName    string `json:"category_name"`
	AccountName     string `json:"account_name"`
	Type            string `json:"type"`
	Amount          string `json:"amount"`
	TransactionDate string `json:"transaction_date"`
}

// DashboardResponse combines all dashboard information.
type DashboardResponse struct {
	Summary            DashboardSummary    `json:"summary"`
	MonthlyOverview    []MonthlyOverview   `json:"monthly_overview"`
	CategoryExpenses   []CategoryExpense   `json:"category_expenses"`
	RecentTransactions []RecentTransaction `json:"recent_transactions"`
}

// getDashboardSummary calculates the user's overall balance and monthly totals.
func getDashboardSummary(
	ctx context.Context,
	db DashboardDB,
	userID any,
) (DashboardSummary, error) {
	// Prepare a structure to store the calculated financial figures.
	var summary DashboardSummary

	// Calculate account balances and current-month income and expenses.
	err := db.QueryRow(
		ctx,
		`
		SELECT
			-- Calculate the total balance across all user accounts.
			COALESCE((
				SELECT SUM(
					a.initial_balance + COALESCE(t.net_balance, 0)
				)
				FROM accounts a
				LEFT JOIN (
					-- Calculate the net transaction amount for each account.
					SELECT
						account_id,
						SUM(
							CASE
								WHEN type = 'income' THEN amount
								ELSE -amount
							END
						) AS net_balance
					FROM transactions
					WHERE user_id = $1
					GROUP BY account_id
				) t ON t.account_id = a.id
				WHERE a.user_id = $1
			), 0)::text,

			-- Calculate income from the current calendar month.
			COALESCE(SUM(amount) FILTER (
				WHERE type = 'income'
				AND transaction_date >= date_trunc('month', CURRENT_DATE)::date
				AND transaction_date < (
					date_trunc('month', CURRENT_DATE) + INTERVAL '1 month'
				)::date
			), 0)::text,

			-- Calculate expenses from the current calendar month.
			COALESCE(SUM(amount) FILTER (
				WHERE type = 'expense'
				AND transaction_date >= date_trunc('month', CURRENT_DATE)::date
				AND transaction_date < (
					date_trunc('month', CURRENT_DATE) + INTERVAL '1 month'
				)::date
			), 0)::text

		FROM transactions
		WHERE user_id = $1
		`,
		userID,
	).Scan(
		&summary.TotalBalance,
		&summary.MonthlyIncome,
		&summary.MonthlyExpense,
	)

	// Return the summary and any database error.
	if err != nil {
		return DashboardSummary{}, err
	}

	return summary, nil
}

// getMonthlyOverview retrieves income and expenses for the last six months.
func getMonthlyOverview(
	ctx context.Context,
	db DashboardDB,
	userID any,
) ([]MonthlyOverview, error) {
	// Retrieve the monthly financial totals from PostgreSQL.
	rows, err := db.Query(
		ctx,
		`
		WITH months AS (
			-- Generate the current month and the previous five months.
			SELECT generate_series(
				date_trunc('month', CURRENT_DATE) - INTERVAL '5 months',
				date_trunc('month', CURRENT_DATE),
				INTERVAL '1 month'
			)::date AS month_start
		),
		monthly_totals AS (
			-- Calculate income and expenses for each month.
			SELECT
				date_trunc('month', transaction_date)::date AS month_start,
				SUM(amount) FILTER (WHERE type = 'income') AS income,
				SUM(amount) FILTER (WHERE type = 'expense') AS expense
			FROM transactions
			WHERE user_id = $1
				AND transaction_date >= (
					date_trunc('month', CURRENT_DATE) - INTERVAL '5 months'
				)::date
				AND transaction_date < (
					date_trunc('month', CURRENT_DATE) + INTERVAL '1 month'
				)::date
			GROUP BY date_trunc('month', transaction_date)
		)
		-- Include all six months, even when no transactions exist.
		SELECT
			to_char(months.month_start, 'YYYY-MM'),
			COALESCE(monthly_totals.income, 0)::text,
			COALESCE(monthly_totals.expense, 0)::text
		FROM months
		LEFT JOIN monthly_totals
			ON months.month_start = monthly_totals.month_start
		ORDER BY months.month_start
		`,
		userID,
	)

	// Return an error if PostgreSQL cannot retrieve the data.
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Prepare a slice to store the six monthly results.
	overview := make([]MonthlyOverview, 0, 6)

	// Read each month's financial totals.
	for rows.Next() {
		var month MonthlyOverview

		// Copy the database values into the monthly structure.
		if err := rows.Scan(
			&month.Month,
			&month.Income,
			&month.Expense,
		); err != nil {
			return nil, err
		}

		// Add the month to the overview.
		overview = append(overview, month)
	}

	// Check whether an error occurred while reading the rows.
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return overview, nil
}

// getCategoryExpenses retrieves expense totals and their active budgets.
func getCategoryExpenses(
	ctx context.Context,
	db DashboardDB,
	userID any,
) ([]CategoryExpense, error) {
	// Retrieve spending and budget information for each expense category.
	rows, err := db.Query(
		ctx,
		`
		WITH active_budgets AS (
			-- Select the most recently started active budget for each category.
			SELECT DISTINCT ON (category_id)
				category_id,
				amount,
				period_start,
				period_end
			FROM budgets
			WHERE user_id = $1
				AND category_id IS NOT NULL
				AND CURRENT_DATE BETWEEN period_start AND period_end
			ORDER BY category_id, period_start DESC, created_at DESC
		)
		SELECT
			c.id::text,
			c.name,
			COALESCE(SUM(t.amount), 0)::text,
			COALESCE(ab.amount, 0)::text
		FROM categories c
		LEFT JOIN active_budgets ab
			ON ab.category_id = c.id
		LEFT JOIN transactions t
			ON t.category_id = c.id
			AND t.user_id = $1
			AND t.type = 'expense'
			AND t.transaction_date >= COALESCE(
				ab.period_start,
				date_trunc('month', CURRENT_DATE)::date
			)
			AND t.transaction_date < COALESCE(
				ab.period_end + 1,
				(date_trunc('month', CURRENT_DATE) + INTERVAL '1 month')::date
			)
		WHERE c.type = 'expense'
			AND (c.user_id IS NULL OR c.user_id = $1)
		GROUP BY c.id, c.name, ab.amount, ab.category_id
		HAVING COALESCE(SUM(t.amount), 0) > 0
			OR ab.category_id IS NOT NULL
		ORDER BY COALESCE(SUM(t.amount), 0) DESC
		`,
		userID,
	)

	// Return an error if the database query fails.
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Prepare a slice for the category spending results.
	expenses := make([]CategoryExpense, 0)

	// Read each category's spending and budget information.
	for rows.Next() {
		var expense CategoryExpense

		// Copy the database values into the category structure.
		if err := rows.Scan(
			&expense.CategoryID,
			&expense.CategoryName,
			&expense.Spent,
			&expense.Budget,
		); err != nil {
			return nil, err
		}

		// Add the category to the results.
		expenses = append(expenses, expense)
	}

	// Check for errors while reading the database rows.
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return expenses, nil
}

// getRecentTransactions retrieves the five most recent user transactions.
func getRecentTransactions(
	ctx context.Context,
	db DashboardDB,
	userID any,
) ([]RecentTransaction, error) {
	// Retrieve recent transactions together with their category and account names.
	rows, err := db.Query(
		ctx,
		`
		SELECT
			t.id::text,
			COALESCE(t.description, ''),
			c.name,
			a.name,
			t.type,
			t.amount::text,
			t.transaction_date::text
		FROM transactions t
		INNER JOIN categories c
			ON c.id = t.category_id
		INNER JOIN accounts a
			ON a.id = t.account_id
		WHERE t.user_id = $1
		ORDER BY t.transaction_date DESC, t.created_at DESC
		LIMIT 5
		`,
		userID,
	)

	// Return an error if the database query fails.
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Prepare a slice for the recent transactions.
	transactions := make([]RecentTransaction, 0, 5)

	// Read each transaction returned by PostgreSQL.
	for rows.Next() {
		var transaction RecentTransaction

		// Copy the database values into the transaction structure.
		if err := rows.Scan(
			&transaction.ID,
			&transaction.Description,
			&transaction.CategoryName,
			&transaction.AccountName,
			&transaction.Type,
			&transaction.Amount,
			&transaction.TransactionDate,
		); err != nil {
			return nil, err
		}

		// Add the transaction to the results.
		transactions = append(transactions, transaction)
	}

	// Check for errors while reading database rows.
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}

// GetDashboard retrieves all dashboard information for the authenticated user.
func GetDashboard(db DashboardDB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Retrieve the authenticated user's ID from the middleware.
		userID, exists := c.Get("userID")

		// Reject requests without an authenticated user.
		if !exists {
			c.JSON(401, gin.H{"error": "Unauthorized"})
			return
		}

		// Prepare the complete dashboard response.
		var dashboard DashboardResponse

		// Retrieve the financial summary.
		summary, err := getDashboardSummary(
			c.Request.Context(), db, userID,
		)
		if err != nil {
			c.JSON(500, gin.H{"error": "Could not retrieve dashboard summary"})
			return
		}
		dashboard.Summary = summary

		// Retrieve the six-month income and expense overview.
		overview, err := getMonthlyOverview(
			c.Request.Context(), db, userID,
		)
		if err != nil {
			c.JSON(500, gin.H{"error": "Could not retrieve monthly overview"})
			return
		}
		dashboard.MonthlyOverview = overview

		// Retrieve spending and budget information by category.
		categoryExpenses, err := getCategoryExpenses(
			c.Request.Context(), db, userID,
		)
		if err != nil {
			c.JSON(500, gin.H{"error": "Could not retrieve category expenses"})
			return
		}
		dashboard.CategoryExpenses = categoryExpenses

		// Retrieve the five most recent transactions.
		recentTransactions, err := getRecentTransactions(
			c.Request.Context(), db, userID,
		)
		if err != nil {
			c.JSON(500, gin.H{"error": "Could not retrieve recent transactions"})
			return
		}
		dashboard.RecentTransactions = recentTransactions

		// Return all dashboard information in one response.
		c.JSON(200, dashboard)
	}
}
