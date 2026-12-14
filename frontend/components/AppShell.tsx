"use client";

import { useEffect, useState } from "react";

// Import the shared sidebar.
import Sidebar from "@/components/Sidebar";
import { getCurrentUser } from "@/lib/auth";

// Define the properties accepted by the application layout.
interface AppShellProps {
  title: string;
  description: string;
  children: React.ReactNode;
}

// Provide a consistent layout for all authenticated pages.
export default function AppShell({
  title,
  description,
  children,
}: AppShellProps) {
  const [firstName, setFirstName] = useState("");
  const [timeGreeting, setTimeGreeting] = useState("Welcome");

  useEffect(() => {
    let isActive = true;

    function updateTimeGreeting() {
      const hour = new Date().getHours();

      if (hour >= 5 && hour < 12) {
        setTimeGreeting("Good morning");
      } else if (hour >= 12 && hour < 17) {
        setTimeGreeting("Good afternoon");
      } else if (hour >= 17 && hour < 21) {
        setTimeGreeting("Good evening");
      } else {
        setTimeGreeting("Good night");
      }
    }

    async function loadUser() {
      const user = await getCurrentUser();

      if (isActive) {
        setFirstName(user?.name?.trim().split(/\s+/)[0] || "");
      }
    }

    updateTimeGreeting();
    loadUser();

    const greetingTimer = window.setInterval(updateTimeGreeting, 60_000);

    return () => {
      isActive = false;
      window.clearInterval(greetingTimer);
    };
  }, []);

  return (
    <main className="flex min-h-screen bg-background">
      {/* Display the shared navigation sidebar. */}
      <Sidebar />

      {/* Display the current page content. */}
      <section className="min-w-0 w-full flex-1 px-4 py-6 md:px-8 md:py-9 xl:px-10">
        <div className="mx-auto w-full max-w-[1440px]">
          {/* Page heading */}
          <div className="mb-8 border-b border-border/80 pb-6">
            <p className="text-xs font-semibold uppercase tracking-[0.18em] text-primary">
              Hi{firstName ? ` ${firstName}` : ""}, {timeGreeting.toLowerCase()}
            </p>
            <h1 className="mt-2 text-2xl font-bold tracking-tight text-foreground md:text-3xl">
              {title}
            </h1>

            <p className="mt-2 text-sm text-muted md:text-base">{description}</p>
          </div>

          {/* Individual page content */}
          {children}
        </div>
      </section>
    </main>
  );
}