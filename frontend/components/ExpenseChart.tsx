"use client"; // Enable client-side React features for Recharts.
// Import the chart components from Recharts.
import {
  PieChart,
  Pie,
  Cell,
  Tooltip,
  ResponsiveContainer,
} from "recharts";

const expenseData = [
  { category: "Food", amount: 9000, budget: 10000 },
  { category: "Transport", amount: 4500, budget: 6000 },
  { category: "Shopping", amount: 6000, budget: 6000 },
  { category: "Bills", amount: 7500, budget: 7000 },
  { category: "Entertainment", amount: 3000, budget: 3000 },
];

const COLORS = ["#15966B", "#4F8FCE", "#E5A14B", "#D97757", "#8B78C6"];
const totalExpenses = expenseData.reduce((total, entry) => total + entry.amount, 0);
const totalBudget = expenseData.reduce((total, entry) => total + entry.budget, 0);
const formatAmount = (amount: number) =>
  `LKR ${amount.toLocaleString("en-LK")}`;

export default function ExpenseChart() {
  return (
    <section className="rounded-lg border border-border bg-card p-5 shadow-sm sm:p-6">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div>
          <h2 className="text-lg font-semibold text-foreground">
            Expense Breakdown
          </h2>
          <p className="mt-1 text-sm text-muted">Monthly spend vs. budget</p>
        </div>
        <span className="rounded-full bg-amber-50 px-3 py-1 text-xs font-medium text-amber-800">
          Demo data
        </span>
      </div>

      <div className="mt-5 grid items-center gap-5 md:grid-cols-[minmax(220px,0.9fr)_1.1fr] md:gap-8">
        <div
          className="relative mx-auto h-60 w-full max-w-[280px]"
          role="img"
          aria-label={`Donut chart showing ${formatAmount(totalExpenses)} spent of a ${formatAmount(totalBudget)} sample budget this month`}
        >
          <ResponsiveContainer width="100%" height="100%">
            <PieChart>
              <Pie
                data={expenseData}
                dataKey="amount"
                nameKey="category"
                cx="50%"
                cy="50%"
                outerRadius={92}
                innerRadius={66}
                paddingAngle={3}
                stroke="none"
              >
                {expenseData.map((entry, index) => (
                  <Cell key={entry.category} fill={COLORS[index]} />
                ))}
              </Pie>
              <Tooltip
                formatter={(value) => [formatAmount(Number(value)), "Spent"]}
                contentStyle={{
                  borderRadius: "8px",
                  borderColor: "#E5ECE8",
                  boxShadow: "0 4px 14px rgba(23, 43, 39, 0.1)",
                }}
              />
            </PieChart>
          </ResponsiveContainer>
          <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center">
            <span className="text-xs font-medium text-muted">Spent this month</span>
            <span className="mt-1 text-lg font-bold text-foreground">
              {formatAmount(totalExpenses)}
            </span>
            <span className="mt-1 text-[11px] text-muted">
              of {formatAmount(totalBudget)} budget
            </span>
          </div>
        </div>

        <ul className="divide-y divide-border" aria-label="Spending versus budget by category">
          {expenseData.map((entry, index) => {
            const percentage = Math.round((entry.amount / entry.budget) * 100);
            const isOverBudget = percentage > 100;
            const isNearBudget = percentage >= 80;

            return (
              <li
                key={entry.category}
                className="py-3 first:pt-0 last:pb-0"
              >
                <div className="flex items-center justify-between gap-3">
                  <div className="flex min-w-0 items-center gap-3">
                    <span
                      className="h-3 w-3 shrink-0 rounded-sm"
                      style={{ backgroundColor: COLORS[index] }}
                      aria-hidden="true"
                    />
                    <span className="truncate text-sm font-medium text-foreground">
                      {entry.category}
                    </span>
                  </div>
                  <span
                    className={`shrink-0 text-xs font-semibold ${
                      isOverBudget
                        ? "text-expense"
                        : isNearBudget
                          ? "text-amber-700"
                          : "text-primary"
                    }`}
                  >
                    {percentage}% used
                  </span>
                </div>
                <div className="mt-1 flex justify-between gap-3 text-xs text-muted">
                  <span>{formatAmount(entry.amount)} spent</span>
                  <span>Budget {formatAmount(entry.budget)}</span>
                </div>
                <div
                  className="mt-2 h-1.5 overflow-hidden rounded-full bg-background"
                  role="progressbar"
                  aria-label={`${entry.category} budget used`}
                  aria-valuemin={0}
                  aria-valuemax={100}
                  aria-valuenow={Math.min(percentage, 100)}
                >
                  <div
                    className={`h-full rounded-full ${
                      isOverBudget
                        ? "bg-expense"
                        : isNearBudget
                          ? "bg-amber-500"
                          : "bg-primary"
                    }`}
                    style={{ width: `${Math.min(percentage, 100)}%` }}
                  />
                </div>
              </li>
            );
          })}
        </ul>
      </div>
    </section>
  );
}
