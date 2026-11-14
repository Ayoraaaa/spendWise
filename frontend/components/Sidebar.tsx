import Image from "next/image";
import {
  ArrowLeftRight,
  Landmark,
  LayoutDashboard,
  Wallet,
} from "lucide-react";

// Navigation items displayed in the sidebar.
const navigationItems = [
  { name: "Dashboard", icon: LayoutDashboard, active: true },
  { name: "Transactions", icon: ArrowLeftRight, active: false },
  { name: "Budgets", icon: Wallet, active: false },
  { name: "Accounts", icon: Landmark, active: false },
];

export default function Sidebar() {
  return (
    <aside className="flex min-h-screen w-64 shrink-0 flex-col border-r border-border bg-card p-6">

      {/* SpendWise brand */}
      {/* SpendWise brand */}
        <div className="flex w-full max-w-[208px] aspect-[208/114] justify-center overflow-hidden">
        <Image
            src="/spendwise-logo.png"
            alt="SpendWise"
            width={208}
            height={114}
            priority
            className="h-full w-full scale-[1.03] object-contain"
        />
        </div>
            {/* Navigation section */}
      <nav className="mt-12 flex-1">
        <p className="mb-4 px-3 text-xs font-semibold uppercase tracking-wider text-muted">
          Menu
        </p>

        <div className="space-y-2">
          {navigationItems.map((item) => (
            <a
              key={item.name}
              href="#"
              className={`flex items-center gap-3 rounded-lg px-4 py-3 text-sm font-medium transition-colors ${
                item.active
                  ? "bg-primary text-white"
                  : "text-muted hover:bg-background hover:text-foreground"
              }`}
            >
              <item.icon className="h-5 w-5 shrink-0" aria-hidden="true" />
              {item.name}
            </a>
          ))}
        </div>
      </nav>

      {/* User profile section */}
      <div className="border-t border-border pt-5">
        <div className="flex items-center gap-3">
          <div className="flex h-10 w-10 items-center justify-center rounded-full bg-background font-semibold text-primary">
            A
          </div>

          <div>
            <p className="text-sm font-semibold text-foreground">
              Account
            </p>
            <p className="text-xs text-muted">
              Personal Finance
            </p>
          </div>
        </div>
      </div>

    </aside>
  );
}
