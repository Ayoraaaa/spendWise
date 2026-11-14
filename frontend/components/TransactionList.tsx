
// Define the structure of a transaction.
interface Transaction {
  name: string;
  category: string;
  date: string;
  amount: string;
  type: "income" | "expense";
}

// Sample transactions for the initial dashboard design.
const transactions: Transaction[] = [
  {
    name: "Monthly Salary",
    category: "Salary",
    date: "Nov 12, 2026",
    amount: "+ LKR 80,000",
    type: "income",
  },
  {
    name: "Grocery Shopping",
    category: "Food",
    date: "Nov 11, 2026",
    amount: "- LKR 5,500",
    type: "expense",
  },
  {
    name: "Electricity Bill",
    category: "Utilities",
    date: "Nov 09, 2026",
    amount: "- LKR 3,200",
    type: "expense",
  },
];

// Display the recent transactions.
export default function TransactionList() {
  return (
    <section className="rounded-xl border border-border bg-card p-6 shadow-sm">
      {/* Section heading */}
      <h2 className="text-lg font-semibold text-foreground">
        Recent Transactions
      </h2>

      {/* Transaction rows */}
      <div className="mt-5 divide-y divide-border">
        {transactions.map((transaction, index) => (
          <div
            key={index}
            className="flex items-center justify-between gap-4 py-4"
          >
            {/* Transaction name and category */}
            <div>
              <p className="font-medium text-foreground">
                {transaction.name}
              </p>

              <p className="mt-1 text-sm text-muted">
                {transaction.category} · {transaction.date}
              </p>
            </div>

            {/* Amount with income/expense colour */}
            <p
              className={`whitespace-nowrap font-semibold ${
                transaction.type === "income"
                  ? "text-primary"
                  : "text-expense"
              }`}
            >
              {transaction.amount}
            </p>
          </div>
        ))}
      </div>
    </section>
  );
}
