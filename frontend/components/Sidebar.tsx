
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
    <aside className="flex min-h-screen w-20 shrink-0 flex-col border-r border-border bg-card p-3 md:w-64 md:p-6">

      {/* SpendWise brand and logo */}
      <div className="flex w-full aspect-[208/114] justify-center overflow-hidden md:max-w-[208px]">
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
      <nav className="mt-8 flex-1">
        {/* Hide the Menu heading on compact screens */}
        <p className="mb-4 hidden px-3 text-xs font-semibold uppercase tracking-wider text-muted md:block">
          Menu
        </p>

        <div className="space-y-2">
          {navigationItems.map((item) => (
            <a
              key={item.name}
              href="#"
              title={item.name}
              aria-label={item.name}
              className={`flex items-center justify-center gap-3 rounded-lg px-3 py-3 text-sm font-medium transition-colors md:justify-start md:px-4 ${
                item.active
                  ? "bg-primary text-white"
                  : "text-muted hover:bg-background hover:text-foreground"
              }`}
            >
              {/* Display the navigation icon */}
              <item.icon
                className="h-5 w-5 shrink-0"
                aria-hidden="true"
              />

              {/* Display navigation text only on desktop */}
              <span className="hidden md:inline">{item.name}</span>
            </a>
          ))}
        </div>
      </nav>

      {/* User profile section */}
      <div className="border-t border-border pt-5">
        <div className="flex items-center justify-center gap-3 md:justify-start">

          {/* User avatar */}
          <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-background font-semibold text-primary">
            A
          </div>

          {/* Hide profile details on compact screens */}
          <div className="hidden min-w-0 md:block">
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
