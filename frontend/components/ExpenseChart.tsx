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
  { category: "Food", amount: 9000 },
  { category: "Transport", amount: 4500 },
  { category: "Shopping", amount: 6000 },
  { category: "Bills", amount: 7500 },
  { category: "Entertainment", amount: 3000 },
];

const COLORS = ["#15966B", "#4F8FCE", "#E5A14B", "#D97757", "#8B78C6"];
const totalExpenses = expenseData.reduce((total, entry) => total + entry.amount, 0);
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
          <p className="mt-1 text-sm text-muted">This month by category</p>
        </div>
        <span className="rounded-full bg-background px-3 py-1 text-xs font-medium text-muted">
          5 categories
        </span>
      </div>

      <div className="mt-5 grid items-center gap-5 md:grid-cols-[minmax(220px,0.9fr)_1.1fr] md:gap-8">
        <div
          className="relative mx-auto h-60 w-full max-w-[280px]"
          role="img"
          aria-label={`Donut chart showing ${formatAmount(totalExpenses)} in expenses this month`}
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
            <span className="text-xs font-medium text-muted">Total spent</span>
            <span className="mt-1 text-xl font-bold text-foreground">
              {formatAmount(totalExpenses)}
            </span>
          </div>
        </div>

        <ul className="divide-y divide-border" aria-label="Expenses by category">
          {expenseData.map((entry, index) => {
            const percentage = Math.round((entry.amount / totalExpenses) * 100);

            return (
              <li
                key={entry.category}
                className="flex items-center justify-between gap-3 py-3 first:pt-0 last:pb-0"
              >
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
                <div className="shrink-0 text-right">
                  <span className="block text-sm font-semibold text-foreground">
                    {formatAmount(entry.amount)}
                  </span>
                  <span className="text-xs text-muted">{percentage}%</span>
                </div>
              </li>
            );
          })}
        </ul>
      </div>
    </section>
  );
}
