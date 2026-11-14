
// Import the reusable dashboard components.
import Sidebar from "@/components/Sidebar";
import SummaryCard from "@/components/SummaryCard";
import TransactionList from "@/components/TransactionList";
import ExpenseChart from "@/components/ExpenseChart";

export default function Home() {
  return (
    <main className="flex min-h-screen bg-background">
      {/* Left navigation */}
      <Sidebar />

      {/* Main dashboard content */}
      <section className="min-w-0 w-full flex-1 p-4 md:p-8">
        {/* Dashboard heading */}
        <div>
          <h1 className="text-2xl font-bold text-foreground md:text-3xl">            
            Welcome to SpendWise
          </h1>

          <p className="mt-2 text-muted">
            Manage your money with clarity and confidence.
          </p>
        </div>

        {/* Financial summary cards */}
        <div className="mt-8 grid grid-cols-1 gap-6 lg:grid-cols-3">
          {/* Total money available */}
          <SummaryCard
            title="Total Balance"
            amount="LKR 150,000.00"
            description="Across all your accounts"
          />

          {/* Money received */}
          <SummaryCard
            title="Total Income"
            amount="LKR 80,000.00"
            description="Income this month"
          />

          {/* Money spent */}
          <SummaryCard
            title="Total Expenses"
            amount="LKR 30,000.00"
            description="Expenses this month"
          />

        </div>

        
          {/* Arrange transactions and expense chart in a responsive layout */}
          <div className="mt-8 grid grid-cols-1 gap-6 xl:grid-cols-2">

            {/* Recent transactions section */}
            <TransactionList />

            {/* Expense breakdown section */}
            <ExpenseChart />

          </div>

      </section>
    </main>
  );
}
