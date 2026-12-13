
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
import {
  Banknote,
  CreditCard,
  Landmark,
  Pencil,
  PiggyBank,
  Plus,
  Trash2,
  TrendingUp,
  Wallet,
  type LucideIcon,
} from "lucide-react";

const accountTypes: {
  value: string;
  label: string;
  icon: LucideIcon;
}[] = [
  { value: "cash", label: "Cash", icon: Banknote },
  { value: "checking", label: "Checking", icon: Landmark },
  { value: "savings", label: "Savings", icon: PiggyBank },
  { value: "credit", label: "Credit", icon: CreditCard },
  { value: "investment", label: "Investment", icon: TrendingUp },
  { value: "other", label: "Other", icon: Wallet },
];

const accountTypeIcons: Record<string, LucideIcon> = Object.fromEntries(
  accountTypes.map(({ value, icon }) => [value, icon])
);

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
          className="inline-flex items-center gap-2 rounded-xl bg-primary px-5 py-3 text-sm font-semibold text-primary-foreground shadow-sm transition hover:brightness-95"
        >
          <Plus className="h-4 w-4" aria-hidden="true" />
          Add account
        </button>
      </div>

      {/* Account creation and editing form */}
      {showForm && (
        <form
          onSubmit={handleSubmit}
          className="mb-6 rounded-2xl border border-border bg-card p-6 shadow-sm sm:p-7"
        >
          <div className="mb-6 flex items-start gap-3">
            <span className="rounded-xl bg-primary/10 p-3 text-primary">
              <Landmark className="h-5 w-5" aria-hidden="true" />
            </span>
            <div>
              <h2 className="text-xl font-semibold text-foreground">
                {editingId ? "Update account" : "Add an account"}
              </h2>
              <p className="mt-1 text-sm text-muted">
                Keep your financial accounts organized in one place.
              </p>
            </div>
          </div>

          <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
            {/* Account name */}
            <div>
              <label htmlFor="account-name" className="mb-2 block text-sm font-medium text-foreground">
                Account name
              </label>

              <input
                type="text"
                id="account-name"
                name="name"
                value={formData.name}
                onChange={handleChange}
                placeholder="e.g. My Savings"
                required
                className="w-full rounded-xl border border-border bg-background px-4 py-3 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10"
              />
            </div>

            {/* Account type */}
            <div>
              <span className="mb-2 block text-sm font-medium text-foreground">
                Account type
              </span>
              <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
                {accountTypes.map(({ value, label, icon: TypeIcon }) => {
                  const selected = formData.account_type === value;
                  return (
                    <button
                      key={value}
                      type="button"
                      onClick={() =>
                        setFormData((previous) => ({
                          ...previous,
                          account_type: value,
                        }))
                      }
                      aria-pressed={selected}
                      className={`flex items-center gap-2 rounded-xl border px-3 py-2.5 text-sm font-medium transition ${
                        selected
                          ? "border-primary bg-primary/5 text-primary"
                          : "border-border bg-card text-muted hover:bg-background hover:text-foreground"
                      }`}
                    >
                      <TypeIcon className="h-4 w-4 shrink-0" aria-hidden="true" />
                      {label}
                    </button>
                  );
                })}
              </div>
            </div>

            {/* Currency */}
            <div>
              <label htmlFor="account-currency" className="mb-2 block text-sm font-medium text-foreground">
                Currency
              </label>

              <select
                id="account-currency"
                name="currency"
                value={formData.currency}
                onChange={handleChange}
                className="w-full rounded-xl border border-border bg-background px-4 py-3 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10"
              >
                <option value="LKR">LKR - Sri Lankan Rupee</option>
                <option value="USD">USD - US Dollar</option>
                <option value="EUR">EUR - Euro</option>
                <option value="GBP">GBP - British Pound</option>
              </select>
            </div>

            {/* Initial balance */}
            <div>
              <label htmlFor="account-balance" className="mb-2 block text-sm font-medium text-foreground">
                Initial balance
              </label>

              <input
                type="number"
                id="account-balance"
                name="initial_balance"
                value={formData.initial_balance}
                onChange={handleChange}
                min="0"
                step="0.01"
                required
                className="w-full rounded-xl border border-border bg-background px-4 py-3 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10"
              />
            </div>
          </div>

          {/* Display form errors */}
          {error && (
            <p className="mt-4 rounded-lg bg-danger-surface px-4 py-3 text-sm text-danger" role="alert">{error}</p>
          )}

          {/* Form buttons */}
          <div className="mt-6 flex justify-end gap-3">
            <button
              type="button"
              onClick={closeForm}
              className="rounded-xl border border-border px-5 py-3 text-sm font-semibold text-muted transition hover:bg-background"
            >
              Cancel
            </button>

            <button
              type="submit"
              disabled={submitting}
              className="rounded-xl bg-primary px-6 py-3 text-sm font-semibold text-primary-foreground shadow-sm transition hover:brightness-95 disabled:opacity-50"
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
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
          {[0, 1, 2].map((item) => (
            <div key={item} className="h-48 animate-pulse rounded-2xl border border-border bg-card" />
          ))}
        </div>
      )}

      {/* Display errors outside the form */}
      {!loading && error && !showForm && (
        <div className="mb-4 rounded-xl border border-danger/20 bg-danger-surface p-4 text-sm text-danger" role="alert">
          {error}
        </div>
      )}

      {/* Display empty state */}
      {!loading && accounts.length === 0 && (
        <div className="rounded-2xl border border-dashed border-border bg-card px-6 py-14 text-center">
          <span className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-primary/10 text-primary">
            <Landmark className="h-5 w-5" aria-hidden="true" />
          </span>
          <h2 className="text-lg font-semibold text-foreground">
            No accounts yet
          </h2>

          <p className="mt-2 text-sm text-muted">
            Add your first account to get started.
          </p>
        </div>
      )}

      {/* Display accounts as cards */}
      {!loading && accounts.length > 0 && (
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
          {accounts.map((account) => {
            const AccountIcon = accountTypeIcons[account.account_type] ?? Wallet;

            return (
              <article
                key={account.id}
                className="rounded-2xl border border-border bg-card p-5 shadow-sm transition hover:-translate-y-0.5 hover:shadow-md"
              >
                <div className="flex items-start justify-between gap-3">
                  <span className="rounded-xl bg-primary/10 p-3 text-primary">
                    <AccountIcon className="h-5 w-5" aria-hidden="true" />
                  </span>
                  <span className="rounded-full bg-background px-2.5 py-1 text-xs font-medium capitalize text-muted">
                    {account.account_type}
                  </span>
                </div>

                <h2 className="mt-5 truncate text-lg font-semibold text-foreground">
                  {account.name}
                </h2>
                <p className="mt-1 text-sm text-muted">
                  Starting balance · {account.currency}
                </p>
                <p className="mt-2 text-2xl font-bold tracking-tight text-foreground">
                  {formatCurrency(Number(account.initial_balance), account.currency)}
                </p>

                <div className="mt-5 flex items-center justify-end gap-2 border-t border-border pt-4">
                  <button
                    type="button"
                    onClick={() => openEditForm(account)}
                    aria-label={`Edit ${account.name}`}
                    className="inline-flex items-center gap-1.5 rounded-lg px-3 py-2 text-sm font-medium text-muted transition hover:bg-primary/10 hover:text-primary"
                  >
                    <Pencil className="h-4 w-4" aria-hidden="true" />
                    Edit
                  </button>
                  <button
                    type="button"
                    onClick={() => handleDelete(account.id)}
                    disabled={deletingId === account.id}
                    aria-label={`Delete ${account.name}`}
                    className="inline-flex items-center gap-1.5 rounded-lg px-3 py-2 text-sm font-medium text-muted transition hover:bg-danger-surface hover:text-danger disabled:opacity-50"
                  >
                    <Trash2 className="h-4 w-4" aria-hidden="true" />
                    {deletingId === account.id ? "Deleting..." : "Delete"}
                  </button>
                </div>
              </article>
            );
          })}
        </div>
      )}
    </AppShell>
  );
}
