
// Define the structure of the authenticated user.
export interface User {
  id: string;
  name: string;
  email: string;
}

// Check whether the current session token is valid.
export async function getCurrentUser(): Promise<User | null> {
  // Retrieve the session token saved after login.
  const token = sessionStorage.getItem("sessionToken");

  // If there is no token, the user is not logged in.
  if (!token) {
    return null;
  }

  try {
    // Get the backend API address from the environment file.
    const apiUrl = process.env.NEXT_PUBLIC_API_URL;

    // Send the token to the protected backend endpoint.
    const response = await fetch(`${apiUrl}/api/auth/me`, {
      method: "GET",
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });

    // If the backend rejects the token, return no user.
    if (!response.ok) {
      return null;
    }

    // Read the authenticated user's details.
    const data = await response.json();

    // Return the user information.
    return data.user as User;
  } catch (error) {
    // Log unexpected network or API errors.
    console.error("Could not verify the session:", error);
    return null;
  }
}


// End the current user's login session.
export async function logoutUser(): Promise<void> {
  // Retrieve the session token stored after login.
  const token = sessionStorage.getItem("sessionToken");

  try {
    // Get the backend API address.
    const apiUrl = process.env.NEXT_PUBLIC_API_URL;

    // Only contact the backend if a token exists.
    if (token && apiUrl) {
      // Ask the backend to invalidate the session.
      await fetch(`${apiUrl}/api/auth/logout`, {
        method: "POST",
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });
    }
  } finally {
    // Clear the locally stored session information.
    sessionStorage.removeItem("sessionToken");
    sessionStorage.removeItem("user");

    // Redirect the browser to the login page.
    window.location.href = "/login";
  }
}

