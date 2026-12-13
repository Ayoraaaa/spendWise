"use client";

import { useEffect, useState } from "react";
import AppShell from "@/components/AppShell";
import { getCategories, type Category } from "@/lib/categories";
import {
  createBudget,
  deleteBudget,
  getBudgets,
  updateBudget,
  type Budget,
  type BudgetInput,
} from "@/lib/budgets";

function formatCurrency(amount: string | number): string {
  return new Intl.NumberFormat("en-LK", {
    style: "currency",
    currency: "LKR",
  }).format(Number(amount));
}

function formatDate(value: string): string {
  return new Date(`${value.slice(0, 10)}T00:00:00`).toLocaleDateString(
    "en-LK",
    {
      day: "2-digit",
      month: "short",
      year: "numeric",
    }
  );
}

const emptyForm: BudgetInput = {
  category_id: null,
  amount: "",
  period_start: "",
  period_end: "",
};

export default function BudgetsPage() {
  const [budgets, setBudgets] = useState<Budget[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [showForm, setShowForm] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [formData, setFormData] = useState<BudgetInput>(emptyForm);

  useEffect(() => {
    async function loadData() {
      try {
        const [budgetData, categoryData] = await Promise.all([
          getBudgets(),
          getCategories(),
        ]);
        setBudgets(budgetData);
        setCategories(
          categoryData.filter((category) => category.type === "expense")
        );
      } catch (err) {
        setError(
          err instanceof Error ? err.message : "Could not load budgets."
        );
      } finally {
        setLoading(false);
      }
    }

    loadData();
  }, []);

  function openCreateForm() {
    setEditingId(null);
    setFormData(emptyForm);
    setError("");
    setShowForm(true);
  }

  function openEditForm(budget: Budget) {
    setEditingId(budget.id);
    setFormData({
      category_id: budget.category_id,
      amount: budget.amount,
      period_start: budget.period_start.slice(0, 10),
      period_end: budget.period_end.slice(0, 10),
    });
    setError("");
    setShowForm(true);
  }

  function closeForm() {
    setShowForm(false);
    setEditingId(null);
    setError("");
  }

  function handleChange(
    event: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>
  ) {
    const { name, value } = event.target;
    setFormData((previous) => ({
      ...previous,
      [name]:
        name === "category_id" ? (value === "" ? null : value) : value,
    }));
  }

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");

    const amount = Number(formData.amount);
    if (
      !formData.amount.trim() ||
      !Number.isFinite(amount) ||
      amount <= 0 ||
      !formData.period_start ||
      !formData.period_end
    ) {
      setError("Please enter a valid amount and budget period.");
      return;
    }

    if (formData.period_end < formData.period_start) {
      setError("The end date cannot be before the start date.");
      return;
    }

    setSubmitting(true);
    try {
      const details: BudgetInput = {
        ...formData,
        amount: formData.amount.trim(),
      };

      if (editingId) {
        await updateBudget(editingId, details);
      } else {
        await createBudget(details);
      }

      setBudgets(await getBudgets());
      closeForm();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not save the budget."
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete(id: string) {
    if (!window.confirm("Delete this budget? This action cannot be undone.")) {
      return;
    }

    setDeletingId(id);
    setError("");
    try {
      await deleteBudget(id);
      setBudgets((previous) => previous.filter((budget) => budget.id !== id));
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not delete the budget."
      );
    } finally {
      setDeletingId(null);
    }
  }

  return (
    <AppShell
      title="Budgets"
      description="Set spending limits and monitor your progress."
    >
      <div className="mb-6 flex justify-end">
        <button
          type="button"
          onClick={openCreateForm}
          className="rounded-lg bg-primary px-5 py-3 text-sm font-semibold text-white transition hover:opacity-90"
        >
          + Add Budget
        </button>
      </div>

      {showForm && (
        <form
          onSubmit={handleSubmit}
          className="mb-6 rounded-xl border border-border bg-card p-6"
        >
          <h2 className="mb-5 text-lg font-semibold text-foreground">
            {editingId ? "Edit Budget" : "Create a New Budget"}
          </h2>

          <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
            <div>
              <label className="mb-2 block text-sm font-medium">
                Category
              </label>
              <select
                name="category_id"
                value={formData.category_id ?? ""}
                onChange={handleChange}
                className="w-full rounded-lg border border-border bg-background px-4 py-3 text-sm outline-none focus:border-primary"
              >
                <option value="">All expenses</option>
                {categories.map((category) => (
                  <option key={category.id} value={category.id}>
                    {category.name}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label className="mb-2 block text-sm font-medium">
                Budget amount (LKR)
              </label>
              <input
                type="number"
                name="amount"
                value={formData.amount}
                onChange={handleChange}
                min="0.01"
                max="9999999999.99"
                step="0.01"
                placeholder="e.g. 50000.00"
                required
                className="w-full rounded-lg border border-border bg-background px-4 py-3 text-sm outline-none focus:border-primary"
              />
            </div>

            <div>
              <label className="mb-2 block text-sm font-medium">
                Period start
              </label>
              <input
                type="date"
                name="period_start"
                value={formData.period_start}
                onChange={handleChange}
                required
                className="w-full rounded-lg border border-border bg-background px-4 py-3 text-sm outline-none focus:border-primary"
              />
            </div>

            <div>
              <label className="mb-2 block text-sm font-medium">
                Period end
              </label>
              <input
                type="date"
                name="period_end"
                value={formData.period_end}
                onChange={handleChange}
                required
                className="w-full rounded-lg border border-border bg-background px-4 py-3 text-sm outline-none focus:border-primary"
              />
            </div>
          </div>

          {error && <p className="mt-4 text-sm text-red-600">{error}</p>}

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
                  : "Create Budget"}
            </button>
          </div>
        </form>
      )}

      {loading && (
        <p className="text-sm text-muted">Loading your budgets...</p>
      )}

      {!loading && error && !showForm && (
        <div className="mb-4 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700">
          {error}
        </div>
      )}

      {!loading && budgets.length === 0 && (
        <div className="rounded-xl border border-border bg-card p-8 text-center">
          <h2 className="text-lg font-semibold text-foreground">
            No budgets yet
          </h2>
          <p className="mt-2 text-sm text-muted">
            Create a budget to start tracking your spending.
          </p>
        </div>
      )}

      {!loading && budgets.length > 0 && (
        <div className="grid grid-cols-1 gap-5 lg:grid-cols-2">
          {budgets.map((budget) => {
            const amount = Number(budget.amount);
            const spent = Number(budget.spent);
            const remaining = amount - spent;
            const percent = amount > 0 ? Math.min((spent / amount) * 100, 100) : 0;
            const overBudget = spent > amount;

            return (
              <article
                key={budget.id}
                className="rounded-xl border border-border bg-card p-6"
              >
                <div className="flex items-start justify-between gap-4">
                  <div>
                    <h2 className="text-lg font-semibold text-foreground">
                      {budget.category_name}
                    </h2>
                    <p className="mt-1 text-sm text-muted">
                      {formatDate(budget.period_start)} -{" "}
                      {formatDate(budget.period_end)}
                    </p>
                  </div>

                  <div className="flex gap-3 text-sm">
                    <button
                      type="button"
                      onClick={() => openEditForm(budget)}
                      className="font-medium text-primary hover:underline"
                    >
                      Edit
                    </button>
                    <button
                      type="button"
                      onClick={() => handleDelete(budget.id)}
                      disabled={deletingId === budget.id}
                      className="font-medium text-red-600 hover:underline disabled:opacity-50"
                    >
                      {deletingId === budget.id ? "Deleting..." : "Delete"}
                    </button>
                  </div>
                </div>

                <div className="mt-6">
                  <div className="flex items-end justify-between gap-4">
                    <div>
                      <p className="text-sm text-muted">Spent</p>
                      <p className="mt-1 text-xl font-bold text-foreground">
                        {formatCurrency(spent)}
                      </p>
                    </div>
                    <div className="text-right">
                      <p className="text-sm text-muted">Budget</p>
                      <p className="mt-1 font-semibold text-foreground">
                        {formatCurrency(amount)}
                      </p>
                    </div>
                  </div>

                  <div className="mt-4 h-2 overflow-hidden rounded-full bg-border">
                    <div
                      className={`h-full rounded-full ${
                        overBudget ? "bg-expense" : "bg-primary"
                      }`}
                      style={{ width: `${percent}%` }}
                    />
                  </div>

                  <p
                    className={`mt-3 text-sm font-medium ${
                      overBudget ? "text-red-600" : "text-primary"
                    }`}
                  >
                    {overBudget
                      ? `${formatCurrency(Math.abs(remaining))} over budget`
                      : `${formatCurrency(remaining)} remaining`}
                  </p>
                </div>
              </article>
            );
          })}
        </div>
      )}
    </AppShell>
  );
}
