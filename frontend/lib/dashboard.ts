
// Define the financial figures displayed in the summary cards.
export interface DashboardSummary {
  total_balance: string;
  monthly_income: string;
  monthly_expense: string;
}

// Define the income and expense totals for each month.
export interface MonthlyOverview {
  month: string;
  income: string;
  expense: string;
}

// Define spending information for an expense category.
export interface CategoryExpense {
  category_id: string;
  category_name: string;
  spent: string;
  budget: string;
}

// Define the information displayed for a recent transaction.
export interface RecentTransaction {
  id: string;
  description: string;
  category_name: string;
  account_name: string;
  type: "income" | "expense";
  amount: string;
  transaction_date: string;
}

// Define the complete response returned by the dashboard API.
export interface DashboardData {
  summary: DashboardSummary;
  monthly_overview: MonthlyOverview[];
  category_expenses: CategoryExpense[];
  recent_transactions: RecentTransaction[];
}

// Import the reusable API request helper.
import { apiRequest } from "@/lib/api";

// Retrieve all dashboard information for the logged-in user.
export async function getDashboard(): Promise<DashboardData> {
  // Send an authenticated request to the dashboard endpoint.
  return apiRequest<DashboardData>("/api/dashboard");
}
