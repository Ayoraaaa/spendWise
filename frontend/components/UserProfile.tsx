
"use client";

// Import React hooks for managing user information.
import { useEffect, useState } from "react";

// Import the reusable authentication function.

// Import the User type.
import type { User } from "@/lib/auth";

// Import the functions used for session management.
import { getCurrentUser, logoutUser } from "@/lib/auth";
export default function UserProfile() {
  // Store the currently authenticated user's details.
  const [user, setUser] = useState<User | null>(null);

  // Retrieve the user details when the component loads.
  useEffect(() => {
    // Define an asynchronous function to check the session.
    async function loadUser() {
      const currentUser = await getCurrentUser();

      // Update the component with the retrieved user.
      setUser(currentUser);
    }

    // Run the function.
    loadUser();
  }, []);

  
return (
  <div className="flex min-w-0 items-center gap-3">
    {/* Display the user's initial as an avatar. */}
    <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-background font-semibold text-primary">
      {user?.name?.charAt(0).toUpperCase() || "A"}
    </div>

    {/* Display the user's details and logout button. */}
    <div className="min-w-0 flex-1">
      <p className="truncate text-sm font-semibold text-foreground">
        {user?.name || "Account"}
      </p>

      <p className="truncate text-xs text-muted">
        {user?.email || "Personal Finance"}
      </p>

      {/* Call the logout function when clicked. */}
      <button
        onClick={logoutUser}
        className="mt-2 text-xs font-medium text-red-600 hover:underline"
      >
        Log out
      </button>
    </div>
  </div>
);

}
