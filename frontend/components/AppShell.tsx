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
      <section className="min-w-0 w-full flex-1 p-4 md:p-8">
        {/* Page heading */}
        <div>
          <h1 className="text-2xl font-bold text-foreground md:text-3xl">
            {title}
          </h1>

          <p className="mt-2 text-muted">{description}</p>
        </div>

        {/* Individual page content */}
        <div className="mt-8">{children}</div>
      </section>
    </main>
  );
}