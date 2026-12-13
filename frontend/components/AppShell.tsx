// Import the shared sidebar.
import Sidebar from "@/components/Sidebar";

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
              SpendWise · Personal finance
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