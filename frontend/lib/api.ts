
// Define the reusable API request function for SpendWise.

// Define the structure of a possible API error response.
interface ApiErrorResponse {
  error?: string;
  message?: string;
}

// Send an authenticated request to the Go backend.
export async function apiRequest<T>(
  endpoint: string,
  options: RequestInit = {}
): Promise<T> {
  // Get the backend API address from the environment file.
  const apiUrl = process.env.NEXT_PUBLIC_API_URL;

  // Make sure the backend address is configured.
  if (!apiUrl) {
    throw new Error("Backend API address is not configured.");
  }

  // Retrieve the session token from the current browser tab.
  const token = sessionStorage.getItem("sessionToken");

  // Require an authenticated session for these API requests.
  if (!token) {
    throw new Error("Your session has expired. Please log in again.");
  }

  // Prepare the request headers.
  const headers = new Headers(options.headers);

  // Attach the session token to authenticate the request.
  headers.set("Authorization", `Bearer ${token}`);

  // Set JSON content type when sending a request body.
  if (options.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  // Send the request to the backend.
  const response = await fetch(`${apiUrl}${endpoint}`, {
    ...options,
    headers,
  });

  // Clear local session information if authentication has expired.
  if (response.status === 401) {
    sessionStorage.removeItem("sessionToken");
    sessionStorage.removeItem("user");

    throw new Error("Your session has expired. Please log in again.");
  }

  // Handle endpoints that return no response body.
  if (response.status === 204) {
    return undefined as T;
  }

  // Read the response returned by the backend.
  const data = await response.json().catch(() => null);

  // Handle unsuccessful API responses.
  if (!response.ok) {
    const errorData = data as ApiErrorResponse | null;

    throw new Error(
      errorData?.error ||
      errorData?.message ||
      "Something went wrong while communicating with the server."
    );
  }

  // Return the successful response with its expected type.
  return data as T;
}
