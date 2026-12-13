
// Enable client-side rendering for Recharts.
"use client";

// Import the required chart components from Recharts.
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
} from "recharts";

// Import the monthly overview structure from the dashboard service.
import { MonthlyOverview } from "@/lib/dashboard";

// Define the information required by the monthly chart.
interface MonthlyOverviewChartProps {
  data: MonthlyOverview[];
}

// Format amounts as Sri Lankan rupees.
function formatAmount(amount: number): string {
  return `LKR ${amount.toLocaleString("en-LK", {
    maximumFractionDigits: 0,
  })}`;
}

// Convert YYYY-MM into a readable month label.
function formatMonth(month: string): string {
  const date = new Date(`${month}-01T00:00:00`);

  return date.toLocaleDateString("en-LK", {
    month: "short",
    year: "2-digit",
  });
}

// Display the monthly income and expense comparison.
export default function MonthlyOverviewChart({
  data,
}: MonthlyOverviewChartProps) {
  // Convert backend amounts into numbers for Recharts.
  const chartData = data.map((entry) => ({
    month: formatMonth(entry.month),
    income: Number(entry.income),
    expense: Number(entry.expense),
  }));

  return (
    <section className="rounded-xl border border-border bg-card p-6 shadow-sm">
      {/* Display the chart heading and description. */}
      <div>
        <h2 className="text-lg font-semibold text-foreground">
          Income vs. Expenses
        </h2>

        <p className="mt-1 text-sm text-muted">
          Your financial activity over the last six months
        </p>
      </div>

      {/* Display a message if no monthly information is available. */}
      {chartData.length === 0 ? (
        <p className="py-12 text-center text-sm text-muted">
          No monthly financial data available yet.
        </p>
      ) : (
        <div className="mt-6 h-72 w-full">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart
              data={chartData}
              margin={{ top: 10, right: 10, left: 5, bottom: 5 }}
            >
              {/* Add horizontal guide lines. */}
              <CartesianGrid
                strokeDasharray="3 3"
                vertical={false}
                stroke="#E5ECE8"
              />

              {/* Display the month labels along the horizontal axis. */}
              <XAxis
                dataKey="month"
                tickLine={false}
                axisLine={false}
                tick={{ fill: "#64736D", fontSize: 12 }}
              />

              {/* Display the financial amounts along the vertical axis. */}
              <YAxis
                tickFormatter={(value) => formatAmount(Number(value))}
                tickLine={false}
                axisLine={false}
                width={85}
                tick={{ fill: "#64736D", fontSize: 11 }}
              />

              {/* Display exact amounts when hovering over a bar. */}
              <Tooltip
                formatter={(value, name) => [
                  formatAmount(Number(value)),
                  name === "income" ? "Income" : "Expenses",
                ]}
                contentStyle={{
                  borderRadius: "8px",
                  borderColor: "#E5ECE8",
                  boxShadow: "0 4px 14px rgba(23, 43, 39, 0.1)",
                }}
              />

              {/* Explain the colours used for income and expenses. */}
              <Legend />

              {/* Display income using the SpendWise primary colour. */}
              <Bar
                dataKey="income"
                name="Income"
                fill="#15966B"
                radius={[4, 4, 0, 0]}
              />

              {/* Display expenses using the expense colour. */}
              <Bar
                dataKey="expense"
                name="Expenses"
                fill="#D97757"
                radius={[4, 4, 0, 0]}
              />
            </BarChart>
          </ResponsiveContainer>
        </div>
      )}
    </section>
  );
}
