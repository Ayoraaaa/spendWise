
"use client";

// Import React state and form event types.
import { useEffect, useState } from "react";
import type { FormEvent } from "react";

// Import Next.js navigation and image components.
import Link from "next/link";
import Image from "next/image";
import { useRouter } from "next/navigation";

// Import icons.
import { ArrowRight, Eye, EyeOff, LockKeyhole, Mail } from "lucide-react";
import { getCurrentUser } from "@/lib/auth";

// Define the structure of a successful login response.
interface LoginResponse {
  message: string;
  token: string;
  expires_at: string;
  user: {
    id: string;
    name: string;
    email: string;
  };
}

export default function LoginPage() {
  // Access Next.js navigation.
  const router = useRouter();

  // Track password visibility.
  const [showPassword, setShowPassword] = useState(false);

  // Store the entered email and password.
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [rememberMe, setRememberMe] = useState(true);

  // Track loading and error states.
  const [isLoading, setIsLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState("");

  useEffect(() => {
    getCurrentUser().then((user) => {
      if (user) {
        router.replace("/");
      }
    });
  }, [router]);

  // Handle login form submission.
  const handleLogin = async (event: FormEvent<HTMLFormElement>) => {
    // Prevent the browser from refreshing the page.
    event.preventDefault();

    // Clear previous errors and show loading state.
    setErrorMessage("");
    setIsLoading(true);

    try {
      // Get the backend API address from the environment file.
      const apiUrl = process.env.NEXT_PUBLIC_API_URL;

      // Make sure the API address is configured.
      if (!apiUrl) {
        throw new Error("Backend API address is not configured.");
      }

      // Send the login details to the Go backend.
      const response = await fetch(`${apiUrl}/api/auth/login`, {
        method: "POST",

        // Tell the backend that we are sending JSON.
        headers: {
          "Content-Type": "application/json",
        },

        // Convert the login details into JSON.
        body: JSON.stringify({
          email: email,
          password: password,
          remember_me: rememberMe,
        }),
      });

      // Read the response returned by the backend.
      const data = await response.json();

      // Handle unsuccessful login responses.
      if (!response.ok) {
        throw new Error(data.error || "Login failed. Please try again.");
      }

      // Treat the successful response as our login response structure.
      const loginData = data as LoginResponse;

      // Persist the token only when the user selects "Remember me".
      const storage = rememberMe ? localStorage : sessionStorage;
      storage.setItem("sessionToken", loginData.token);
      storage.setItem("user", JSON.stringify(loginData.user));
      const otherStorage = rememberMe ? sessionStorage : localStorage;
      otherStorage.removeItem("sessionToken");
      otherStorage.removeItem("user");

      // Redirect the user to the dashboard.
      router.push("/");
    } catch (error) {
      // Display an understandable error message.
      if (error instanceof Error) {
        setErrorMessage(error.message);
      } else {
        setErrorMessage("Something went wrong. Please try again.");
      }
    } finally {
      // Stop the loading state after the request finishes.
      setIsLoading(false);
    }
  };

  return (
    <main className="flex min-h-screen items-center justify-center bg-background p-4 md:p-8">
      {/* Login card */}
      <div className="w-full max-w-md rounded-3xl border border-border bg-card p-6 shadow-xl shadow-foreground/5 sm:p-9">

        {/* SpendWise logo */}
        <div className="mb-6 flex justify-center">
          <div className="h-[88px] w-40 overflow-hidden rounded-xl bg-white px-2">
            <Image
              src="/spendwise-logo.png"
              alt="SpendWise"
              width={208}
              height={114}
              priority
              className="h-full w-full object-contain [clip-path:inset(2px)]"
            />
          </div>
        </div>

        {/* Welcome heading */}
        <div className="mb-8 text-center">
          <h1 className="text-2xl font-bold text-foreground">
            Welcome back
          </h1>

          <p className="mt-2 text-sm text-muted">
            Sign in to continue managing your finances.
          </p>
        </div>

        {/* Login form */}
        <form className="space-y-5" onSubmit={handleLogin}>

          {/* Email field */}
          <div>
            <label
              htmlFor="email"
              className="mb-2 block text-sm font-medium text-foreground"
            >
              Email address
            </label>

            <div className="relative">
              <Mail className="absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-muted" />

              <input
                id="email"
                type="email"
                placeholder="you@example.com"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                required
                className="w-full rounded-xl border border-border bg-background py-3.5 pl-11 pr-4 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10"
              />
            </div>
          </div>

          {/* Password field */}
          <div>
            <label
              htmlFor="password"
              className="mb-2 block text-sm font-medium text-foreground"
            >
              Password
            </label>

            <div className="relative">
              <LockKeyhole className="absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-muted" />

              <input
                id="password"
                type={showPassword ? "text" : "password"}
                placeholder="Enter your password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                required
                className="w-full rounded-xl border border-border bg-background py-3.5 pl-11 pr-12 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10"
              />

              {/* Toggle password visibility */}
              <button
                type="button"
                onClick={() => setShowPassword(!showPassword)}
                aria-label={showPassword ? "Hide password" : "Show password"}
                className="absolute right-3 top-1/2 -translate-y-1/2 text-muted hover:text-foreground"
              >
                {showPassword ? (
                  <EyeOff className="h-5 w-5" />
                ) : (
                  <Eye className="h-5 w-5" />
                )}
              </button>
            </div>
          </div>

          {/* Remember this browser */}
          <label className="flex cursor-pointer items-center gap-3 text-sm text-foreground">
            <input
              type="checkbox"
              checked={rememberMe}
              onChange={(event) => setRememberMe(event.target.checked)}
              className="h-4 w-4 rounded border-border accent-primary"
            />
            Remember me
          </label>

          {/* Display backend or network errors */}
          {errorMessage && (
            <p className="rounded-xl bg-danger-surface p-3 text-sm text-danger" role="alert">
              {errorMessage}
            </p>
          )}

          {/* Login button */}
          <button
            type="submit"
            disabled={isLoading}
            className="flex w-full items-center justify-center gap-2 rounded-xl bg-primary py-3.5 text-sm font-semibold text-primary-foreground transition hover:brightness-95 disabled:cursor-not-allowed disabled:opacity-60"
          >
            {isLoading ? "Signing in..." : "Sign in"}
            {!isLoading && <ArrowRight className="h-4 w-4" aria-hidden="true" />}
          </button>
        </form>

        {/* Registration link */}
        <p className="mt-6 text-center text-sm text-muted">
          Don&apos;t have an account?{" "}
          <Link
            href="/register"
            className="font-semibold text-primary hover:underline"
          >
            Create an account
          </Link>
        </p>
      </div>
    </main>
  );
}
