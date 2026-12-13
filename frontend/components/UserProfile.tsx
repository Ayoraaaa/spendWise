
"use client";

// Import Next.js navigation.
import { useRouter } from "next/navigation";

// Import React hooks.
import { useEffect, useState } from "react";
import { LogOut, UserRound } from "lucide-react";

// Import authentication functions and the User type.
import { getCurrentUser, logoutUser } from "@/lib/auth";
import type { User } from "@/lib/auth";

export default function UserProfile() {
  // Access Next.js navigation.
  const router = useRouter();

  // Store the authenticated user's details.
  const [user, setUser] = useState<User | null>(null);

  // Retrieve user details when the component loads.
  useEffect(() => {
    async function loadUser() {
      const currentUser = await getCurrentUser();

      // Update the profile with the retrieved user.
      setUser(currentUser);
    }

    loadUser();
  }, []);

  // Handle the logout process.
  async function handleLogout() {
    try {
      // Invalidate the session and clear browser storage.
      await logoutUser();
    } finally {
      // Navigate to the login page.
      router.push("/login");
    }
  }

  return (
    <div className="flex min-w-0 items-center gap-3">
      {/* Display the user's initial as an avatar. */}
      <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-primary/10 font-semibold text-primary">
        {user?.name?.charAt(0).toUpperCase() || <UserRound className="h-5 w-5" aria-hidden="true" />}
      </div>

      {/* Display the user's details and logout button. */}
      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-semibold text-foreground">
          {user?.name || "Account"}
        </p>

        <p className="truncate text-xs text-muted">
          {user?.email || "Personal Finance"}
        </p>

        {/* Execute the logout handler when clicked. */}
        <button
          type="button"
          onClick={handleLogout}
          className="mt-2 inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-xs font-medium text-danger transition hover:bg-danger-surface"
        >
          <LogOut className="h-3.5 w-3.5" aria-hidden="true" />
          Log out
        </button>
      </div>
    </div>
  );
}
