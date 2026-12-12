

"use client";

// Import React hooks for managing page data and form state.
import { useEffect, useState } from "react";

// Import the reusable application layout.
import AppShell from "@/components/AppShell";

// Import account API functions and types.
import {
  getAccounts,
  createAccount,
  type Account,
  type CreateAccountInput,
} from "@/lib/accounts";

// Format account balances as currency.
function formatCurrency(amount: number, currency: string) {
  return new Intl.NumberFormat("en-LK", {
    style: "currency",
    currency,
  }).format(amount);
}

export default function AccountsPage() {
  // Store the accounts retrieved from the backend.
  const [accounts, setAccounts] = useState<Account[]>([]);

  // Track whether accounts are loading.
  const [loading, setLoading] = useState(true);

  // Track whether the form is being submitted.
  const [submitting, setSubmitting] = useState(false);

  // Control whether the account form is visible.
  const [showForm, setShowForm] = useState(false);

  // Store errors from API requests.
  const [error, setError] = useState("");

  // Store the new account's form details.
  const [formData, setFormData] = useState<CreateAccountInput>({
    name: "",
    account_type: "savings",
    currency: "LKR",
    initial_balance: "0",
  });

  // Retrieve accounts when the page first loads.
  useEffect(() => {
    async function loadAccounts() {
      try {
        // Request the user's accounts from the backend.
        const accountData = await getAccounts();

        // Update the page with the retrieved accounts.
        setAccounts(accountData);
      } catch (err) {
        // Display an error if the request fails.
        setError(
          err instanceof Error ? err.message : "Could not load accounts."
        );
      } finally {
        // Stop displaying the loading message.
        setLoading(false);
      }
    }

    loadAccounts();
  }, []);

  // Update a form field when the user enters information.
  function handleChange(
    event: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>
  ) {
    const { name, value } = event.target;

    // Keep the balance as a string for the API request.
    setFormData((previous) => ({
      ...previous,
      [name]: value,
    }));
  }

  // Submit the new account to the backend.
  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");

    // Convert the entered balance to a number for validation.
    const balance = Number(formData.initial_balance);

    // Validate the account name and initial balance.
    if (
      !formData.name.trim() ||
      formData.initial_balance.trim() === "" ||
      !Number.isFinite(balance) ||
      balance < 0
    ) {
      setError("Please enter a valid account name and balance.");
      return;
    }

    setSubmitting(true);

    try {
      // Create the account through the backend API.
      const newAccount = await createAccount({
        ...formData,
        name: formData.name.trim(),
      });

      // Add the newly created account to the displayed list.
      setAccounts((previous) => [...previous, newAccount]);

      // Reset the form after successful creation.
      setFormData({
        name: "",
        account_type: "savings",
        currency: "LKR",
        initial_balance: "0",
      });

      // Close the form.
      setShowForm(false);
    } catch (err) {
      // Display the error returned by the backend.
      setError(
        err instanceof Error ? err.message : "Could not create the account."
      );
    } finally {
      // Enable the submit button again.
      setSubmitting(false);
    }
  }

  return (
    <AppShell
      title="Accounts"
      description="Manage all your financial accounts in one place."
    >
      {/* Page actions */}
      <div className="mb-6 flex justify-end">
        <button
          type="button"
          onClick={() => {
            setShowForm((previous) => !previous);
            setError("");
          }}
          className="rounded-lg bg-primary px-5 py-3 text-sm font-semibold text-white transition hover:opacity-90"
        >
          {showForm ? "Cancel" : "+ Add Account"}
        </button>
      </div>

      {/* Account creation form */}
      {showForm && (
        <form
          onSubmit={handleSubmit}
          className="mb-6 rounded-xl border border-border bg-card p-6"
        >
          <h2 className="mb-5 text-lg font-semibold text-foreground">
            Create a new account
          </h2>

          <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
            {/* Account name */}
            <div>
              <label className="mb-2 block text-sm font-medium">
                Account name
              </label>

              <input
                type="text"
                name="name"
                value={formData.name}
                onChange={handleChange}
                placeholder="e.g. My Savings"
                required
                className="w-full rounded-lg border border-border bg-background px-4 py-3 text-sm outline-none focus:border-primary"
              />
            </div>

            {/* Account type */}
            <div>
              <label className="mb-2 block text-sm font-medium">
                Account type
              </label>

              <select
                name="account_type"
                value={formData.account_type}
                onChange={handleChange}
                className="w-full rounded-lg border border-border bg-background px-4 py-3 text-sm outline-none focus:border-primary"
              >
                <option value="cash">Cash</option>
                <option value="checking">Checking</option>
                <option value="savings">Savings</option>
                <option value="credit">Credit</option>
                <option value="investment">Investment</option>
                <option value="other">Other</option>
              </select>
            </div>

            {/* Currency */}
            <div>
              <label className="mb-2 block text-sm font-medium">
                Currency
              </label>

              <select
                name="currency"
                value={formData.currency}
                onChange={handleChange}
                className="w-full rounded-lg border border-border bg-background px-4 py-3 text-sm outline-none focus:border-primary"
              >
                <option value="LKR">LKR - Sri Lankan Rupee</option>
                <option value="USD">USD - US Dollar</option>
                <option value="EUR">EUR - Euro</option>
                <option value="GBP">GBP - British Pound</option>
              </select>
            </div>

            {/* Initial balance */}
            <div>
              <label className="mb-2 block text-sm font-medium">
                Initial balance
              </label>

              <input
                type="number"
                name="initial_balance"
                value={formData.initial_balance}
                onChange={handleChange}
                min="0"
                step="0.01"
                required
                className="w-full rounded-lg border border-border bg-background px-4 py-3 text-sm outline-none focus:border-primary"
              />
            </div>
          </div>

          {/* Display form errors */}
          {error && (
            <p className="mt-4 text-sm text-red-600">{error}</p>
          )}

          {/* Submit button */}
          <div className="mt-6 flex justify-end">
            <button
              type="submit"
              disabled={submitting}
              className="rounded-lg bg-primary px-6 py-3 text-sm font-semibold text-white transition hover:opacity-90 disabled:opacity-50"
            >
              {submitting ? "Creating..." : "Create Account"}
            </button>
          </div>
        </form>
      )}

      {/* Display account loading state */}
      {loading && (
        <p className="text-sm text-muted">Loading your accounts...</p>
      )}

      {/* Display errors when the form is closed */}
      {!loading && error && !showForm && (
        <div className="mb-4 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700">
          {error}
        </div>
      )}

      {/* Display empty state */}
      {!loading && accounts.length === 0 && (
        <div className="rounded-xl border border-border bg-card p-8 text-center">
          <h2 className="text-lg font-semibold text-foreground">
            No accounts yet
          </h2>

          <p className="mt-2 text-sm text-muted">
            Add your first account to get started.
          </p>
        </div>
      )}

      {/* Display the account table */}
      {!loading && accounts.length > 0 && (
        <div className="overflow-hidden rounded-xl border border-border bg-card">
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="border-b border-border bg-background text-muted">
                <tr>
                  <th className="px-5 py-4 font-medium">Account name</th>
                  <th className="px-5 py-4 font-medium">Account type</th>
                  <th className="px-5 py-4 font-medium">Currency</th>
                  <th className="px-5 py-4 text-right font-medium">
                    Initial balance
                  </th>
                </tr>
              </thead>

              <tbody>
                {accounts.map((account) => (
                  <tr
                    key={account.id}
                    className="border-b border-border last:border-0"
                  >
                    <td className="px-5 py-4 font-medium text-foreground">
                      {account.name}
                    </td>

                    <td className="px-5 py-4 capitalize text-muted">
                      {account.account_type}
                    </td>

                    <td className="px-5 py-4 text-muted">
                      {account.currency}
                    </td>

                    <td className="px-5 py-4 text-right font-medium text-foreground">
                      {formatCurrency(
                        Number(account.initial_balance),
                        account.currency
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </AppShell>
  );
}
