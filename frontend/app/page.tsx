
// Enable client-side React features for fetching dashboard data.
"use client";

// Import React hooks for managing dashboard data and loading states.
import { useEffect, useState } from "react";

// Import the dashboard layout and reusable components.
import AppShell from "@/components/AppShell";
import SummaryCard from "@/components/SummaryCard";
import TransactionList from "@/components/TransactionList";
import ExpenseChart from "@/components/ExpenseChart";
import MonthlyOverviewChart from "@/components/MonthlyOverviewChart";
import { ArrowDownLeft, ArrowUpRight, Wallet } from "lucide-react";

// Import the dashboard API service and response structure.
import { getDashboard, DashboardData } from "@/lib/dashboard";

// Format financial amounts as Sri Lankan rupees.
function formatCurrency(amount: string): string {
  return `LKR ${Number(amount).toLocaleString("en-LK", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

// Display the SpendWise financial dashboard.
export default function Home() {
  // Store the dashboard information returned by the backend.
  const [dashboard, setDashboard] = useState<DashboardData | null>(null);

  // Track whether the dashboard is currently loading.
  const [loading, setLoading] = useState(true);

  // Store any error returned while retrieving dashboard information.
  const [error, setError] = useState<string | null>(null);

  // Retrieve dashboard information when the page first loads.
  useEffect(() => {
    // Prevent state updates if the page is unmounted.
    let isActive = true;

    // Fetch the dashboard information from the backend.
    async function loadDashboard() {
      try {
        const data = await getDashboard();

        // Update the dashboard only if the page is still active.
        if (isActive) {
          setDashboard(data);
        }
      } catch (err) {
        // Display a readable error if the request fails.
        if (isActive) {
          setError(
            err instanceof Error
              ? err.message
              : "Unable to load dashboard information."
          );
        }
      } finally {
        // Stop displaying the loading state.
        if (isActive) {
          setLoading(false);
        }
      }
    }

    // Start retrieving the dashboard information.
    loadDashboard();

    // Clean up when the component is removed.
    return () => {
      isActive = false;
    };
  }, []);

  return (
    <AppShell
      title="Welcome to SpendWise"
      description="A clear picture of your money, all in one place."
    >
      {/* Display a loading message while retrieving dashboard data. */}
      {loading && (
        <div className="rounded-xl border border-border bg-card p-8 text-center">
          <p className="text-sm text-muted">
            Loading your financial dashboard...
          </p>
        </div>
      )}

      {/* Display an error if the dashboard request fails. */}
      {!loading && error && (
        <div
          className="rounded-xl border border-expense bg-card p-6"
          role="alert"
        >
          <h2 className="font-semibold text-foreground">
            Unable to load dashboard
          </h2>

          <p className="mt-2 text-sm text-muted">{error}</p>
        </div>
      )}

      {/* Display the dashboard after successfully retrieving the data. */}
      {!loading && !error && dashboard && (
        <div className="space-y-8">
          {/* Financial summary cards. */}
          <div className="grid grid-cols-1 gap-4 xl:grid-cols-3">
            <SummaryCard
              title="Total Balance"
              amount={formatCurrency(dashboard.summary.total_balance)}
              description="Across all your accounts"
              icon={Wallet}
              tone="green"
            />

            <SummaryCard
              title="Total Income"
              amount={formatCurrency(dashboard.summary.monthly_income)}
              description="Income this month"
              icon={ArrowUpRight}
              tone="blue"
            />

            <SummaryCard
              title="Total Expenses"
              amount={formatCurrency(dashboard.summary.monthly_expense)}
              description="Expenses this month"
              icon={ArrowDownLeft}
              tone="orange"
            />
          </div>

          {/* Six-month income and expense comparison. */}
          <MonthlyOverviewChart
            data={dashboard.monthly_overview}
          />

          {/* Category spending and recent transactions. */}
          <div className="grid grid-cols-1 gap-6 xl:grid-cols-2">
            <ExpenseChart
              expenses={dashboard.category_expenses}
            />

            <TransactionList
              transactions={dashboard.recent_transactions}
            />
          </div>
        </div>
      )}
    </AppShell>
  );
}
