
"use client";

// Import React hooks for managing page data and form state.
import { useEffect, useState } from "react";

// Import the reusable application layout.
import AppShell from "@/components/AppShell";

// Import transaction API functions and types.
import {
  getTransactions,
  createTransaction,
  updateTransaction,
  deleteTransaction,
  type Transaction,
  type TransactionInput,
} from "@/lib/transactions";

// Import account API functions and types.
import { getAccounts, type Account } from "@/lib/accounts";

// Import category API functions and types.
import { getCategories, type Category } from "@/lib/categories";
import {
  ArrowDownLeft,
  ArrowUpRight,
  Pencil,
  Plus,
  ReceiptText,
  Trash2,
} from "lucide-react";

export default function TransactionsPage() {
  // Store transactions retrieved from the backend.
  const [transactions, setTransactions] = useState<Transaction[]>([]);

  // Store accounts used by transactions.
  const [accounts, setAccounts] = useState<Account[]>([]);

  // Store available transaction categories.
  const [categories, setCategories] = useState<Category[]>([]);

  // Track whether page data is loading.
  const [loading, setLoading] = useState(true);

  // Track whether the form is being submitted.
  const [submitting, setSubmitting] = useState(false);

  // Control whether the transaction form is visible.
  const [showForm, setShowForm] = useState(false);

  // Store the ID of the transaction being edited.
  const [editingId, setEditingId] = useState<string | null>(null);

  // Store the ID of the transaction being deleted.
  const [deletingId, setDeletingId] = useState<string | null>(null);

  // Store errors from API requests.
  const [error, setError] = useState("");

  // Store transaction form details.
  const [formData, setFormData] = useState<TransactionInput>({
    account_id: "",
    category_id: "",
    type: "expense",
    amount: "",
    description: "",
    transaction_date: "",
  });

  // Retrieve transactions, accounts, and categories when the page loads.
  useEffect(() => {
    async function loadPageData() {
      try {
        // Fetch all three resources from the backend.
        const [transactionData, accountData, categoryData] =
          await Promise.all([
            getTransactions(),
            getAccounts(),
            getCategories(),
          ]);

        // Save the retrieved data in React state.
        setTransactions(transactionData);
        setAccounts(accountData);
        setCategories(categoryData);
      } catch (err) {
        // Display an error if any request fails.
        setError(
          err instanceof Error
            ? err.message
            : "Could not load transaction data."
        );
      } finally {
        // Stop displaying the loading message.
        setLoading(false);
      }
    }

    loadPageData();
  }, []);


  // Get categories that match the currently selected transaction type.
  const availableCategories = categories.filter(
    (category) => category.type === formData.type
  );

  // Update form fields when the user enters or selects information.
  function handleChange(
    event: React.ChangeEvent<
      HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement
    >
  ) {
    const { name, value } = event.target;

    // Update the selected form field.
    setFormData((previous) => ({
      ...previous,
      [name]: value,
    }));
  }

  // Open a blank form for creating a transaction.
  function openCreateForm() {
    setEditingId(null);

    setFormData({
      account_id: accounts[0]?.id ?? "",
      category_id: categories.find(
        (category) => category.type === "expense"
      )?.id ?? "",
      type: "expense",
      amount: "",
      description: "",
      transaction_date: new Date().toISOString().split("T")[0],
    });

    setError("");
    setShowForm(true);
  }

  // Open the form with the selected transaction's details.
  function openEditForm(transaction: Transaction) {
    setEditingId(transaction.id);

    setFormData({
      account_id: transaction.account_id,
      category_id: transaction.category_id,
      type: transaction.type,
      amount: transaction.amount,
      description: transaction.description,
      transaction_date: transaction.transaction_date.slice(0, 10),
    });

    setError("");
    setShowForm(true);
  }

  // Close the form and clear its editing state.
  function closeForm() {
    setShowForm(false);
    setEditingId(null);
    setError("");
  }

  // Create a transaction or update an existing one.
  async function handleSubmit(
    event: React.FormEvent<HTMLFormElement>
  ) {
    event.preventDefault();
    setError("");

    // Convert the amount into a number for validation.
    const amount = Number(formData.amount);

    // Check that all required information is valid
    if (
      !formData.account_id ||
      !formData.category_id ||
      !formData.transaction_date ||
      !Number.isFinite(amount) ||
      amount <= 0
    ) {
      setError("Please complete all required fields with a valid amount.");
      return;
    }

    setSubmitting(true);

    try {
      // Prepare the transaction details before sending them.
      const transactionDetails: TransactionInput = {
        ...formData,
        amount: formData.amount.trim(),
        description: formData.description.trim(),
      };

      if (editingId) {
        // Update the existing transaction.
        await updateTransaction(editingId, transactionDetails);
      } else {
        // Create a new transaction.
        await createTransaction(transactionDetails);
      }

      // Refresh the list using the latest backend records.
      const refreshedTransactions = await getTransactions();
      setTransactions(refreshedTransactions);

      // Close the form after a successful operation.
      closeForm();
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Could not save the transaction."
      );
    } finally {
      setSubmitting(false);
    }
  }

  // Delete the selected transaction after confirmation.
  async function handleDelete(id: string) {
    const confirmed = window.confirm(
      "Are you sure you want to delete this transaction? This action cannot be undone."
    );

    if (!confirmed) {
      return;
    }

    setDeletingId(id);
    setError("");

    try {
      // Send the delete request to the backend.
      await deleteTransaction(id);

      // Remove the deleted transaction from the displayed list.
      setTransactions((previous) =>
        previous.filter((transaction) => transaction.id !== id)
      );
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Could not delete the transaction."
      );
    } finally {
      setDeletingId(null);
    }
  }

  // Format transaction amounts using Sri Lankan Rupees.
  function formatCurrency(amount: string) {
    return new Intl.NumberFormat("en-LK", {
      style: "currency",
      currency: "LKR",
    }).format(Number(amount));
  }

  return (
    <AppShell
      title="Transactions"
      description="Track and manage your income and expenses."
    >
      
<>
  {/* Page actions */}
  <div className="mb-6 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
    <div>
      <h2 className="text-lg font-semibold text-foreground">Activity ledger</h2>
      <p className="mt-1 text-sm text-muted">
        {transactions.length} {transactions.length === 1 ? "transaction" : "transactions"} recorded
      </p>
    </div>
    <button
      type="button"
      onClick={openCreateForm}
      disabled={accounts.length === 0 || categories.length === 0}
      className="inline-flex items-center justify-center gap-2 rounded-xl bg-primary px-5 py-3 text-sm font-semibold text-primary-foreground shadow-sm transition hover:brightness-95 disabled:opacity-50"
    >
      <Plus className="h-4 w-4" aria-hidden="true" />
      Add transaction
    </button>
  </div>

  {/* Transaction creation and editing form */}
  {showForm && (
    <form
      onSubmit={handleSubmit}
      className="mb-6 rounded-2xl border border-border bg-card p-6 shadow-sm sm:p-7"
    >
      <div className="mb-6 flex items-start gap-3">
        <span className="rounded-xl bg-primary/10 p-3 text-primary">
          <ReceiptText className="h-5 w-5" aria-hidden="true" />
        </span>
        <div>
          <h2 className="text-xl font-semibold text-foreground">
            {editingId ? "Update transaction" : "Add a transaction"}
          </h2>
          <p className="mt-1 text-sm text-muted">
            Record a payment or income so your overview stays up to date.
          </p>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
        {/* Transaction type */}
        <div>
          <span className="mb-2 block text-sm font-medium text-foreground">
            Transaction type
          </span>
          <div className="grid grid-cols-2 gap-2 rounded-xl bg-background p-1.5">
            {(["expense", "income"] as const).map((type) => {
              const isSelected = formData.type === type;
              const TypeIcon = type === "expense" ? ArrowDownLeft : ArrowUpRight;
              return (
                <button
                  key={type}
                  type="button"
                  onClick={() => {
                    const matchingCategory = categories.find(
                      (category) => category.type === type
                    );
                    setFormData((previous) => ({
                      ...previous,
                      type,
                      category_id: matchingCategory?.id ?? "",
                    }));
                  }}
                  aria-pressed={isSelected}
                  className={`flex items-center justify-center gap-2 rounded-lg px-3 py-2.5 text-sm font-semibold transition ${
                    isSelected
                      ? "bg-card text-foreground shadow-sm"
                      : "text-muted hover:text-foreground"
                  }`}
                >
                  <TypeIcon
                    className={`h-4 w-4 ${
                      type === "expense" ? "text-expense" : "text-primary"
                    }`}
                    aria-hidden="true"
                  />
                  {type === "expense" ? "Expense" : "Income"}
                </button>
              );
            })}
          </div>
        </div>

        {/* Account selection */}
        <div>
          <label className="mb-2 block text-sm font-medium text-foreground">
            Account
          </label>
          <select
            name="account_id"
            value={formData.account_id}
            onChange={handleChange}
            required
            className="w-full rounded-xl border border-border bg-background px-4 py-3 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10"
          >
            <option value="">Select an account</option>
            {accounts.map((account) => (
              <option key={account.id} value={account.id}>
                {account.name}
              </option>
            ))}
          </select>
        </div>

        {/* Category selection */}
        <div>
          <label className="mb-2 block text-sm font-medium text-foreground">
            Category
          </label>
          <select
            name="category_id"
            value={formData.category_id}
            onChange={handleChange}
            required
            disabled={availableCategories.length === 0}
            className="w-full rounded-xl border border-border bg-background px-4 py-3 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10 disabled:opacity-50"
          >
            <option value="">Select a category</option>
            {availableCategories.map((category) => (
              <option key={category.id} value={category.id}>
                {category.name}
              </option>
            ))}
          </select>
        </div>

        {/* Transaction amount */}
        <div>
          <label className="mb-2 block text-sm font-medium text-foreground">
            Amount (LKR)
          </label>
          <input
            type="number"
            name="amount"
            value={formData.amount}
            onChange={handleChange}
            min="0.01"
            max="9999999999.99"
            step="0.01"
            placeholder="e.g. 5000.00"
            required
            className="w-full rounded-xl border border-border bg-background px-4 py-3 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10"
          />
        </div>

        {/* Transaction date */}
        <div>
          <label className="mb-2 block text-sm font-medium text-foreground">
            Date
          </label>
          <input
            type="date"
            name="transaction_date"
            value={formData.transaction_date}
            onChange={handleChange}
            required
            className="w-full rounded-xl border border-border bg-background px-4 py-3 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10"
          />
        </div>

        {/* Description */}
        <div>
          <label className="mb-2 block text-sm font-medium text-foreground">
            Description
          </label>
          <input
            type="text"
            name="description"
            value={formData.description}
            onChange={handleChange}
            placeholder="e.g. Monthly grocery shopping"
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
          className="rounded-xl border border-border px-5 py-3 text-sm font-semibold text-muted hover:bg-background"
        >
          Cancel
        </button>

        <button
          type="submit"
          disabled={submitting || accounts.length === 0 || availableCategories.length === 0}
          className="rounded-xl bg-primary px-6 py-3 text-sm font-semibold text-primary-foreground shadow-sm transition hover:brightness-95 disabled:opacity-50"
        >
          {submitting
            ? "Saving..."
            : editingId
              ? "Save Changes"
              : "Create Transaction"}
        </button>
      </div>
    </form>
  )}


<>
  {/* Display loading state */}
  {loading && (
    <div className="space-y-3">
      {[0, 1, 2, 3].map((item) => (
        <div key={item} className="h-16 animate-pulse rounded-xl border border-border bg-card" />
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
  {!loading && transactions.length === 0 && (
    <div className="rounded-2xl border border-dashed border-border bg-card px-6 py-14 text-center">
      <span className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-primary/10 text-primary">
        <ReceiptText className="h-5 w-5" aria-hidden="true" />
      </span>
      <h2 className="text-lg font-semibold text-foreground">
        No transactions yet
      </h2>

      <p className="mt-2 text-sm text-muted">
        Add your first income or expense to get started.
      </p>
    </div>
  )}

  {/* Display the transactions table */}
  {!loading && transactions.length > 0 && (
    <div className="overflow-hidden rounded-2xl border border-border bg-card shadow-sm">
      <div className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-border bg-background/70 text-muted">
            <tr>
              <th className="px-5 py-4 font-medium">Description</th>
              <th className="px-5 py-4 font-medium">Category</th>
              <th className="px-5 py-4 font-medium">Account</th>
              <th className="px-5 py-4 font-medium">Date</th>
              <th className="px-5 py-4 text-right font-medium">Amount</th>
              <th className="px-5 py-4 text-center font-medium">Actions</th>
            </tr>
          </thead>

          <tbody>
            {transactions.map((transaction) => {
              // Find the account linked to this transaction.
              const account = accounts.find(
                (item) => item.id === transaction.account_id
              );

              // Find the category linked to this transaction.
              const category = categories.find(
                (item) => item.id === transaction.category_id
              );

              // Format the transaction date for display.
              const formattedDate = new Date(
                `${transaction.transaction_date.slice(0, 10)}T00:00:00`
              ).toLocaleDateString("en-LK", {
                day: "2-digit",
                month: "short",
                year: "numeric",
              });

              return (
                <tr
                  key={transaction.id}
                  className="border-b border-border transition-colors last:border-0 hover:bg-background/70"
                >
                  <td className="px-5 py-4 font-medium text-foreground">
                    <div className="flex items-center gap-3">
                      <span
                        className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-xl ${
                          transaction.type === "income"
                            ? "bg-primary/10 text-primary"
                            : "bg-warning-surface text-expense"
                        }`}
                      >
                        {transaction.type === "income" ? (
                          <ArrowUpRight className="h-4 w-4" aria-hidden="true" />
                        ) : (
                          <ArrowDownLeft className="h-4 w-4" aria-hidden="true" />
                        )}
                      </span>
                      <span className="truncate">
                        {transaction.description || "No description"}
                      </span>
                    </div>
                  </td>

                  <td className="px-5 py-4 text-muted">
                    {category?.name ?? "Unknown category"}
                  </td>

                  <td className="px-5 py-4 text-muted">
                    {account?.name ?? "Unknown account"}
                  </td>

                  <td className="px-5 py-4 whitespace-nowrap text-muted">
                    {formattedDate}
                  </td>

                  <td
                    className={`px-5 py-4 text-right font-semibold whitespace-nowrap ${
                      transaction.type === "income"
                        ? "text-primary"
                        : "text-expense"
                    }`}
                  >
                    {transaction.type === "income" ? "+" : "-"}
                    {formatCurrency(transaction.amount)}
                  </td>

                  {/* Transaction editing and deletion actions */}
                  <td className="px-5 py-4">
                    <div className="flex justify-center gap-1">
                      <button
                        type="button"
                        onClick={() => openEditForm(transaction)}
                        aria-label={`Edit ${transaction.description || "transaction"}`}
                        title="Edit transaction"
                        className="rounded-lg p-2 text-muted transition hover:bg-primary/10 hover:text-primary"
                      >
                        <Pencil className="h-4 w-4" aria-hidden="true" />
                      </button>

                      <button
                        type="button"
                        onClick={() => handleDelete(transaction.id)}
                        disabled={deletingId === transaction.id}
                        aria-label={`Delete ${transaction.description || "transaction"}`}
                        title={deletingId === transaction.id ? "Deleting..." : "Delete transaction"}
                        className="rounded-lg p-2 text-muted transition hover:bg-danger-surface hover:text-danger disabled:opacity-50"
                      >
                        {deletingId === transaction.id ? (
                          <span className="text-xs">…</span>
                        ) : (
                          <Trash2 className="h-4 w-4" aria-hidden="true" />
                        )}
                      </button>
                    </div>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  )}
</>

</>

    </AppShell>
  );
}
