
// Import the transaction structure returned by the dashboard API.
import { RecentTransaction } from "@/lib/dashboard";
import { ArrowDownLeft, ArrowUpRight, ReceiptText } from "lucide-react";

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
    <section className="rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6">
      {/* Section heading */}
      <div className="flex items-center gap-3">
        <span className="rounded-xl bg-primary/10 p-2.5 text-primary">
          <ReceiptText className="h-5 w-5" aria-hidden="true" />
        </span>
        <div>
          <h2 className="text-lg font-semibold text-foreground">
            Recent Transactions
          </h2>
          <p className="mt-0.5 text-sm text-muted">Your latest activity</p>
        </div>
      </div>

      {/* Display a message when there are no transactions. */}
      {transactions.length === 0 ? (
        <div className="mt-5 rounded-xl bg-background px-5 py-8 text-center">
          <p className="text-sm font-medium text-foreground">
            Nothing to show yet
          </p>
          <p className="mt-1 text-sm text-muted">
            Your latest income and expenses will appear here.
          </p>
        </div>
      ) : (
        /* Display the real transactions returned by the backend. */
        <div className="mt-5 divide-y divide-border">
          {transactions.map((transaction) => (
            <div
              key={transaction.id}
              className="flex items-center justify-between gap-3 py-4"
            >
              {/* Transaction description and related information */}
              <div className="flex min-w-0 items-center gap-3">
                <span
                  className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-xl ${
                    transaction.type === "income"
                      ? "bg-primary/10 text-primary"
                      : "bg-warning-surface text-expense"
                  }`}
                >
                  {transaction.type === "income" ? (
                    <ArrowUpRight className="h-4 w-4" aria-hidden="true" />
                  ) : (
                    <ArrowDownLeft className="h-4 w-4" aria-hidden="true" />
                  )}
                </span>
                <div className="min-w-0">
                  <p className="truncate font-medium text-foreground">
                    {transaction.description || transaction.category_name}
                  </p>

                  <p className="mt-1 truncate text-sm text-muted">
                    {transaction.category_name} · {transaction.account_name}
                  </p>

                  <p className="mt-1 text-xs text-muted">
                    {formatDate(transaction.transaction_date)}
                  </p>
                </div>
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
