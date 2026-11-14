
// Define the information each summary card needs.
interface SummaryCardProps {
  title: string;
  amount: string;
  description: string;
}

// Create a reusable card component.
export default function SummaryCard({
  title,
  amount,
  description,
}: SummaryCardProps) {
  return (
    <div className="rounded-xl border border-border bg-card p-6 shadow-sm">
      {/* Card heading */}
      <p className="text-sm font-medium text-muted">
        {title}
      </p>

      {/* Financial amount */}
      <h2 className="mt-3 text-2xl font-bold text-foreground">
        {amount}
      </h2>

      {/* Additional information */}
      <p className="mt-2 text-sm text-muted">
        {description}
      </p>
    </div>
  );
}
