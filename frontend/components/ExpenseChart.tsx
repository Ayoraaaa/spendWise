
// Enable client-side rendering for Recharts.
"use client";

// Import the chart components from Recharts.
import {
  PieChart,
  Pie,
  Cell,
  Tooltip,
  ResponsiveContainer,
} from "recharts";
import { PieChart as PieChartIcon } from "lucide-react";

// Import the category expense structure from the dashboard service.
import { CategoryExpense } from "@/lib/dashboard";

// Define the information required by the expense chart.
interface ExpenseChartProps {
  expenses: CategoryExpense[];
}

// Define the colours used for different expense categories.
const COLORS = ["#15966B", "#4F8FCE", "#E5A14B", "#D97757", "#8B78C6"];

// Format amounts as Sri Lankan rupees.
const formatAmount = (amount: number) =>
  `LKR ${amount.toLocaleString("en-LK", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;

// Display the expense breakdown using real dashboard data.
export default function ExpenseChart({ expenses }: ExpenseChartProps) {
  // Convert the backend's string amounts into numbers for calculations.
  const expenseData = expenses.map((entry) => ({
    ...entry,
    amount: Number(entry.spent),
    budgetAmount: Number(entry.budget),
  }));

  // Calculate total spending across all displayed categories.
  const totalExpenses = expenseData.reduce(
    (total, entry) => total + entry.amount,
    0
  );

  // Calculate the total budget across displayed categories.
  const totalBudget = expenseData.reduce(
    (total, entry) => total + entry.budgetAmount,
    0
  );

  return (
    <section className="rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6">
      {/* Display the chart heading. */}
      <div className="flex items-start gap-3">
        <span className="rounded-xl bg-warning-surface p-2.5 text-warning">
          <PieChartIcon className="h-5 w-5" aria-hidden="true" />
        </span>
        <div>
          <h2 className="text-lg font-semibold text-foreground">
            Expense Breakdown
          </h2>
          <p className="mt-1 text-sm text-muted">
            Spending versus budget by category
          </p>
        </div>
      </div>

      {/* Display a message when there is no spending information. */}
      {expenseData.length === 0 ? (
        <div className="mt-5 flex flex-col items-center rounded-xl bg-background px-6 py-10 text-center">
          <p className="text-sm font-medium text-foreground">
            No expense breakdown yet
          </p>
          <p className="mt-1 text-sm text-muted">
            Your categorized spending will show up here.
          </p>
        </div>
      ) : (
        <div className="mt-5 grid items-center gap-5 md:grid-cols-[minmax(220px,0.9fr)_1.1fr] md:gap-8">
          {/* Display the expense donut chart. */}
          <div
            className="relative mx-auto h-60 w-full max-w-[280px]"
            role="img"
            aria-label={`Donut chart showing ${formatAmount(totalExpenses)} spent`}
          >
            <ResponsiveContainer width="100%" height="100%">
              <PieChart>
                <Pie
                  data={expenseData}
                  dataKey="amount"
                  nameKey="category_name"
                  cx="50%"
                  cy="50%"
                  outerRadius={92}
                  innerRadius={66}
                  paddingAngle={3}
                  stroke="none"
                >
                  {expenseData.map((entry, index) => (
                    <Cell
                      key={entry.category_id}
                      fill={COLORS[index % COLORS.length]}
                    />
                  ))}
                </Pie>

                {/* Show category spending when hovering over a chart section. */}
                <Tooltip
                  formatter={(value) => [
                    formatAmount(Number(value)),
                    "Spent",
                  ]}
                  contentStyle={{
                    borderRadius: "12px",
                    borderColor: "var(--border)",
                    backgroundColor: "var(--card)",
                    color: "var(--foreground)",
                    boxShadow: "0 8px 24px rgba(0, 0, 0, 0.18)",
                  }}
                />
              </PieChart>
            </ResponsiveContainer>

            {/* Display total spending in the centre of the donut. */}
            <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center">
              <span className="text-xs font-medium text-muted">
                Total spent
              </span>
              <span className="mt-1 text-lg font-bold text-foreground">
                {formatAmount(totalExpenses)}
              </span>
              <span className="mt-1 text-[11px] text-muted">
                of {formatAmount(totalBudget)} budget
              </span>
            </div>
          </div>

          {/* Display spending and budget information for each category. */}
          <ul
            className="divide-y divide-border"
            aria-label="Spending versus budget by category"
          >
            {expenseData.map((entry, index) => {
              // Calculate budget usage only when a budget exists.
              const percentage =
                entry.budgetAmount > 0
                  ? Math.round(
                      (entry.amount / entry.budgetAmount) * 100
                    )
                  : 0;

              // Identify categories that exceed or approach their budgets.
              const isOverBudget =
                entry.budgetAmount > 0 && percentage > 100;
              const isNearBudget =
                entry.budgetAmount > 0 &&
                percentage >= 80 &&
                percentage <= 100;

              return (
                <li
                  key={entry.category_id}
                  className="py-3 first:pt-0 last:pb-0"
                >
                  {/* Display the category name and budget status. */}
                  <div className="flex items-center justify-between gap-3">
                    <div className="flex min-w-0 items-center gap-3">
                      <span
                        className="h-3 w-3 shrink-0 rounded-sm"
                        style={{
                          backgroundColor: COLORS[index % COLORS.length],
                        }}
                        aria-hidden="true"
                      />
                      <span className="truncate text-sm font-medium text-foreground">
                        {entry.category_name}
                      </span>
                    </div>

                    <span
                      className={`shrink-0 text-xs font-semibold ${
                        isOverBudget
                          ? "text-expense"
                          : isNearBudget
                            ? "text-warning"
                            : "text-primary"
                      }`}
                    >
                      {entry.budgetAmount > 0
                        ? `${percentage}% used`
                        : "No budget"}
                    </span>
                  </div>

                  {/* Display the spending and budget amounts. */}
                  <div className="mt-1 flex justify-between gap-3 text-xs text-muted">
                    <span>{formatAmount(entry.amount)} spent</span>
                    <span>
                      Budget{" "}
                      {formatAmount(entry.budgetAmount)}
                    </span>
                  </div>

                  {/* Display the category's budget progress. */}
                  <div
                    className="mt-2 h-1.5 overflow-hidden rounded-full bg-background"
                    role="progressbar"
                    aria-label={`${entry.category_name} budget used`}
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-valuenow={Math.min(percentage, 100)}
                  >
                    <div
                      className={`h-full rounded-full ${
                        isOverBudget
                          ? "bg-expense"
                          : isNearBudget
                            ? "bg-warning"
                            : "bg-primary"
                      }`}
                      style={{
                        width: `${Math.min(percentage, 100)}%`,
                      }}
                    />
                  </div>
                </li>
              );
            })}
          </ul>
        </div>
      )}
    </section>
  );
}
