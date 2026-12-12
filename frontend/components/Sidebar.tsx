"use client";

// Import Next.js navigation components.
import Link from "next/link";
import { usePathname } from "next/navigation";
import Image from "next/image";

// Import the profile component.
import UserProfile from "./UserProfile";

// Import icons for the navigation menu.
import {
  ArrowLeftRight,
  Landmark,
  LayoutDashboard,
  Wallet,
  Tags,
} from "lucide-react";

// Define the navigation items and their page URLs.
const navigationItems = [
  { name: "Dashboard", href: "/", icon: LayoutDashboard },
  { name: "Transactions", href: "/transactions", icon: ArrowLeftRight },
  { name: "Budgets", href: "/budgets", icon: Wallet },
  { name: "Accounts", href: "/accounts", icon: Landmark },
  { name: "Categories", href: "/categories", icon: Tags },
];

export default function Sidebar() {
  // Get the current page URL.
  const pathname = usePathname();

  return (
    <aside className="flex min-h-screen w-20 shrink-0 flex-col border-r border-border bg-card p-3 md:w-64 md:p-6">
      {/* SpendWise logo */}
      <div className="flex aspect-[208/114] w-full justify-center overflow-hidden md:max-w-[208px]">
        <Image
          src="/spendwise-logo.png"
          alt="SpendWise"
          width={208}
          height={114}
          priority
          className="h-full w-full scale-[1.03] object-contain"
        />
      </div>

      {/* Main navigation */}
      <nav className="mt-8 flex-1">
        <p className="mb-4 hidden px-3 text-xs font-semibold uppercase tracking-wider text-muted md:block">
          Menu
        </p>

        <div className="space-y-2">
          {navigationItems.map((item) => {
            // Highlight the current page in the sidebar.
            const isActive =
              item.href === "/"
                ? pathname === "/"
                : pathname.startsWith(item.href);

            return (
              <Link
                key={item.name}
                href={item.href}
                title={item.name}
                aria-label={item.name}
                aria-current={isActive ? "page" : undefined}
                className={`flex items-center justify-center gap-3 rounded-lg px-3 py-3 text-sm font-medium transition-colors md:justify-start md:px-4 ${
                  isActive
                    ? "bg-primary text-white"
                    : "text-muted hover:bg-background hover:text-foreground"
                }`}
              >
                <item.icon
                  className="h-5 w-5 shrink-0"
                  aria-hidden="true"
                />
                <span className="hidden md:inline">{item.name}</span>
              </Link>
            );
          })}
        </div>
      </nav>

      {/* User profile and logout */}
      <div className="border-t border-border pt-5">
        <UserProfile />
      </div>
    </aside>
  );
}