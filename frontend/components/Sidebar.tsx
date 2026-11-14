
export default function Sidebar() {
  // Render the navigation section of the dashboard.
  return (
    <aside className="w-64 min-h-screen bg-card border-r border-border p-6">
      {/* Application name */}
      <h1 className="text-2xl font-bold text-primary">
        SpendWise
      </h1>

      {/* Navigation links */}
      <nav className="mt-10 space-y-3">
        <a href="#" className="block rounded-lg bg-primary px-4 py-3 text-white">
          Dashboard
        </a>

        <a href="#" className="block rounded-lg px-4 py-3 text-muted hover:bg-background">
          Transactions
        </a>

        <a href="#" className="block rounded-lg px-4 py-3 text-muted hover:bg-background">
          Budgets
        </a>

        <a href="#" className="block rounded-lg px-4 py-3 text-muted hover:bg-background">
          Accounts
        </a>
      </nav>
    </aside>
  );
}
