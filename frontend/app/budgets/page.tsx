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
import {
  CalendarRange,
  CircleDollarSign,
  Pencil,
  Plus,
  Target,
  Trash2,
} from "lucide-react";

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
          className="inline-flex items-center gap-2 rounded-xl bg-primary px-5 py-3 text-sm font-semibold text-primary-foreground shadow-sm transition hover:brightness-95"
        >
          <Plus className="h-4 w-4" aria-hidden="true" />
          Add budget
        </button>
      </div>

      {showForm && (
        <form
          onSubmit={handleSubmit}
          className="mb-6 rounded-2xl border border-border bg-card p-6 shadow-sm sm:p-7"
        >
          <div className="mb-6 flex items-start gap-3">
            <span className="rounded-xl bg-primary/10 p-3 text-primary">
              <Target className="h-5 w-5" aria-hidden="true" />
            </span>
            <div>
              <h2 className="text-xl font-semibold text-foreground">
                {editingId ? "Adjust your budget" : "Set a spending target"}
              </h2>
              <p className="mt-1 text-sm text-muted">
                Choose what to track and the dates you want to cover.
              </p>
            </div>
          </div>

          <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
            <div>
              <label className="mb-2 block text-sm font-medium text-foreground">
                Category
              </label>
              <select
                name="category_id"
                value={formData.category_id ?? ""}
                onChange={handleChange}
                className="w-full rounded-xl border border-border bg-background px-4 py-3 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10"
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
              <label className="mb-2 block text-sm font-medium text-foreground">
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
                className="w-full rounded-xl border border-border bg-background px-4 py-3 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10"
              />
            </div>

            <div>
              <label className="mb-2 block text-sm font-medium text-foreground">
                Period start
              </label>
              <input
                type="date"
                name="period_start"
                value={formData.period_start}
                onChange={handleChange}
                required
                className="w-full rounded-xl border border-border bg-background px-4 py-3 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10"
              />
            </div>

            <div>
              <label className="mb-2 block text-sm font-medium text-foreground">
                Period end
              </label>
              <input
                type="date"
                name="period_end"
                value={formData.period_end}
                onChange={handleChange}
                required
                className="w-full rounded-xl border border-border bg-background px-4 py-3 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10"
              />
            </div>
          </div>

          {error && <p className="mt-4 rounded-lg bg-danger-surface px-4 py-3 text-sm text-danger" role="alert">{error}</p>}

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
              disabled={submitting}
              className="rounded-xl bg-primary px-6 py-3 text-sm font-semibold text-primary-foreground shadow-sm transition hover:brightness-95 disabled:opacity-50"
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
        <div className="grid grid-cols-1 gap-5 lg:grid-cols-2">
          {[0, 1].map((item) => (
            <div key={item} className="h-56 animate-pulse rounded-2xl border border-border bg-card" />
          ))}
        </div>
      )}

      {!loading && error && !showForm && (
        <div className="mb-4 rounded-xl border border-danger/20 bg-danger-surface p-4 text-sm text-danger" role="alert">
          {error}
        </div>
      )}

      {!loading && budgets.length === 0 && (
        <div className="rounded-2xl border border-dashed border-border bg-card px-6 py-14 text-center">
          <span className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-primary/10 text-primary">
            <Target className="h-5 w-5" aria-hidden="true" />
          </span>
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
                className="rounded-2xl border border-border bg-card p-5 shadow-sm transition hover:-translate-y-0.5 hover:shadow-md sm:p-6"
              >
                <div className="flex items-start justify-between gap-4">
                  <div className="flex min-w-0 items-start gap-3">
                    <span className="rounded-xl bg-primary/10 p-2.5 text-primary">
                      <CircleDollarSign className="h-5 w-5" aria-hidden="true" />
                    </span>
                    <div className="min-w-0">
                      <h2 className="truncate text-lg font-semibold text-foreground">
                        {budget.category_name}
                      </h2>
                      <p className="mt-1 flex items-center gap-1.5 text-sm text-muted">
                        <CalendarRange className="h-3.5 w-3.5" aria-hidden="true" />
                        {formatDate(budget.period_start)} -{" "}
                        {formatDate(budget.period_end)}
                      </p>
                    </div>
                  </div>

                  <div className="flex shrink-0 gap-1">
                    <button
                      type="button"
                      onClick={() => openEditForm(budget)}
                      aria-label={`Edit ${budget.category_name} budget`}
                      title="Edit budget"
                      className="rounded-lg p-2 text-muted transition hover:bg-primary/10 hover:text-primary"
                    >
                      <Pencil className="h-4 w-4" aria-hidden="true" />
                    </button>
                    <button
                      type="button"
                      onClick={() => handleDelete(budget.id)}
                      disabled={deletingId === budget.id}
                      aria-label={`Delete ${budget.category_name} budget`}
                      title={deletingId === budget.id ? "Deleting..." : "Delete budget"}
                      className="rounded-lg p-2 text-muted transition hover:bg-danger-surface hover:text-danger disabled:opacity-50"
                    >
                      {deletingId === budget.id ? (
                        <span className="text-xs">…</span>
                      ) : (
                        <Trash2 className="h-4 w-4" aria-hidden="true" />
                      )}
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
                      overBudget ? "text-danger" : "text-primary"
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
