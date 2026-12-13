
// Import the transaction structure returned by the dashboard API.
import { RecentTransaction } from "@/lib/dashboard";

// Define the information required by the transaction list.
interface TransactionListProps {
  transactions: RecentTransaction[];
}

// Format transaction amounts as Sri Lankan rupees.
function formatCurrency(amount: string): string {
  return `LKR ${Number(amount).toLocaleString("en-LK", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

// Format transaction dates for display.
function formatDate(date: string): string {
  return new Date(`${date}T00:00:00`).toLocaleDateString("en-LK", {
    month: "short",
    day: "numeric",
    year: "numeric",
  });
}

// Display the five most recent transactions.
export default function TransactionList({
  transactions,
}: TransactionListProps) {
  return (
    <section className="rounded-xl border border-border bg-card p-6 shadow-sm">
      {/* Section heading */}
      <h2 className="text-lg font-semibold text-foreground">
        Recent Transactions
      </h2>

      {/* Display a message when there are no transactions. */}
      {transactions.length === 0 ? (
        <p className="mt-5 py-6 text-center text-sm text-muted">
          No transactions yet. Add your first transaction to see it here.
        </p>
      ) : (
        /* Display the real transactions returned by the backend. */
        <div className="mt-5 divide-y divide-border">
          {transactions.map((transaction) => (
            <div
              key={transaction.id}
              className="flex items-center justify-between gap-4 py-4"
            >
              {/* Transaction description and related information */}
              <div className="min-w-0">
                <p className="truncate font-medium text-foreground">
                  {transaction.description || transaction.category_name}
                </p>

                <p className="mt-1 text-sm text-muted">
                  {transaction.category_name} · {transaction.account_name}
                </p>

                <p className="mt-1 text-xs text-muted">
                  {formatDate(transaction.transaction_date)}
                </p>
              </div>

              {/* Display income and expenses using different colours. */}
              <p
                className={`whitespace-nowrap font-semibold ${
                  transaction.type === "income"
                    ? "text-primary"
                    : "text-expense"
                }`}
              >
                {transaction.type === "income" ? "+" : "-"}
                {formatCurrency(transaction.amount)}
              </p>
            </div>
          ))}
        </div>
      )}
    </section>
  );
}
