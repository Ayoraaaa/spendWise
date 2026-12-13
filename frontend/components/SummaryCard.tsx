
import type { LucideIcon } from "lucide-react";

// Define the information each summary card needs.
interface SummaryCardProps {
  title: string;
  amount: string;
  description: string;
  icon: LucideIcon;
  tone: "green" | "blue" | "orange";
}

// Create a reusable card component.
export default function SummaryCard({
  title,
  amount,
  description,
  icon: Icon,
  tone,
}: SummaryCardProps) {
  const toneStyles = {
    green: "bg-positive-surface text-positive",
    blue: "bg-info-surface text-info",
    orange: "bg-warning-surface text-warning",
  };

  return (
    <div className="rounded-2xl border border-border bg-card p-5 shadow-sm transition hover:-translate-y-0.5 hover:shadow-md sm:p-6">
      <div className="flex items-start justify-between gap-4">
        <div>
          <p className="text-sm font-medium text-muted">{title}</p>
          <h2 className="mt-3 text-2xl font-bold tracking-tight text-foreground sm:text-3xl">
            {amount}
          </h2>
        </div>
        <span className={`rounded-xl p-3 ${toneStyles[tone]}`}>
          <Icon className="h-5 w-5" aria-hidden="true" />
        </span>
      </div>
      <p className="mt-3 text-sm text-muted">{description}</p>
    </div>
  );
}
