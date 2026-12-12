
"use client";

// Import React hooks for managing page data and form state.
import { useEffect, useState } from "react";

// Import the reusable application layout.
import AppShell from "@/components/AppShell";

// Import account API functions and types.
import {
  getAccounts,
  createAccount,
  updateAccount,
  deleteAccount,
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

  // Store the ID of the account currently being edited.
  const [editingId, setEditingId] = useState<string | null>(null);

  // Store the ID of the account waiting for deletion confirmation.
  const [deletingId, setDeletingId] = useState<string | null>(null);

  // Store errors from API requests.
  const [error, setError] = useState("");

  // Store the form details.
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
        const accountData = await getAccounts();
        setAccounts(accountData);
      } catch (err) {
        setError(
          err instanceof Error ? err.message : "Could not load accounts."
        );
      } finally {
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

    setFormData((previous) => ({
      ...previous,
      [name]: value,
    }));
  }

  // Open a blank form for creating an account.
  function openCreateForm() {
    setEditingId(null);

    setFormData({
      name: "",
      account_type: "savings",
      currency: "LKR",
      initial_balance: "0",
    });

    setError("");
    setShowForm(true);
  }

  // Open the form with the selected account's details.
  function openEditForm(account: Account) {
    setEditingId(account.id);

    setFormData({
      name: account.name,
      account_type: account.account_type,
      currency: account.currency,
      initial_balance: String(account.initial_balance),
    });

    setError("");
    setShowForm(true);
  }

  // Close the form and clear its state.
  function closeForm() {
    setShowForm(false);
    setEditingId(null);
    setError("");
  }

  // Create a new account or update an existing account.
  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");

    // Convert the entered balance to a number for validation.
    const balance = Number(formData.initial_balance);

    // Validate the account name and balance.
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
      // Prepare the account details for the backend.
      const accountDetails = {
        ...formData,
        name: formData.name.trim(),
      };

      if (editingId) {
        // Update the existing account.
                // Send the update request to the backend.
        await updateAccount(editingId, accountDetails);

        // Retrieve the latest accounts from the backend.
        // This avoids relying on the response structure of the PUT endpoint.
        const refreshedAccounts = await getAccounts();

        // Update the account table with the latest database records.
        setAccounts(refreshedAccounts);
        } else {
        // Create a new account.
        const newAccount = await createAccount(accountDetails);

        // Add the new account to the displayed list.
        setAccounts((previous) => [...previous, newAccount]);
      }

      // Close the form after a successful operation.
      closeForm();

      // Reset the form fields.
      setFormData({
        name: "",
        account_type: "savings",
        currency: "LKR",
        initial_balance: "0",
      });
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Could not save the account."
      );
    } finally {
      setSubmitting(false);
    }
  }

  // Delete the selected account after confirmation.
  async function handleDelete(id: string) {
    const confirmed = window.confirm(
      "Are you sure you want to delete this account? This action cannot be undone."
    );

    if (!confirmed) {
      return;
    }

    setDeletingId(id);
    setError("");

    try {
      // Send the delete request to the backend.
      await deleteAccount(id);

      // Remove the deleted account from the displayed list.
      setAccounts((previous) =>
        previous.filter((account) => account.id !== id)
      );
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Could not delete the account."
      );
    } finally {
      setDeletingId(null);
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
          onClick={openCreateForm}
          className="rounded-lg bg-primary px-5 py-3 text-sm font-semibold text-white transition hover:opacity-90"
        >
          + Add Account
        </button>
      </div>

      {/* Account creation and editing form */}
      {showForm && (
        <form
          onSubmit={handleSubmit}
          className="mb-6 rounded-xl border border-border bg-card p-6"
        >
          <h2 className="mb-5 text-lg font-semibold text-foreground">
            {editingId ? "Edit Account" : "Create a New Account"}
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

          {/* Form buttons */}
          <div className="mt-6 flex justify-end gap-3">
            <button
              type="button"
              onClick={closeForm}
              className="rounded-lg border border-border px-5 py-3 text-sm font-medium text-muted hover:bg-background"
            >
              Cancel
            </button>

            <button
              type="submit"
              disabled={submitting}
              className="rounded-lg bg-primary px-6 py-3 text-sm font-semibold text-white transition hover:opacity-90 disabled:opacity-50"
            >
              {submitting
                ? "Saving..."
                : editingId
                  ? "Save Changes"
                  : "Create Account"}
            </button>
          </div>
        </form>
      )}

      {/* Display loading state */}
      {loading && (
        <p className="text-sm text-muted">Loading your accounts...</p>
      )}

      {/* Display errors outside the form */}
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

      {/* Display the accounts table */}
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
                  <th className="px-5 py-4 text-center font-medium">
                    Actions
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

                    {/* Account editing and deletion actions */}
                    <td className="px-5 py-4">
                      <div className="flex justify-center gap-3">
                        <button
                          type="button"
                          onClick={() => openEditForm(account)}
                          className="font-medium text-primary hover:underline"
                        >
                          Edit
                        </button>

                        <button
                          type="button"
                          onClick={() => handleDelete(account.id)}
                          disabled={deletingId === account.id}
                          className="font-medium text-red-600 hover:underline disabled:opacity-50"
                        >
                          {deletingId === account.id
                            ? "Deleting..."
                            : "Delete"}
                        </button>
                      </div>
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
