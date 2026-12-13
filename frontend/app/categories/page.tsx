
"use client";

// Import React hooks for managing page data and form state.
import { useEffect, useState } from "react";

// Import the reusable application layout.
import AppShell from "@/components/AppShell";

// Import category API functions and types.
import {
  getCategories,
  createCategory,
  updateCategory,
  deleteCategory,
  type Category,
  type CreateCategoryInput,
} from "@/lib/categories";
import {
  ArrowDownLeft,
  ArrowUpRight,
  Layers3,
  Pencil,
  Plus,
  Search,
  Tag,
  Trash2,
} from "lucide-react";

export default function CategoriesPage() {
  // Store categories retrieved from the backend.
  const [categories, setCategories] = useState<Category[]>([]);

  // Track the loading and submission states.
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);

  // Control the category form.
  const [showForm, setShowForm] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);

  // Track the category currently being deleted.
  const [deletingId, setDeletingId] = useState<string | null>(null);

  // Store the selected category tab.
  const [activeTab, setActiveTab] = useState<"expense" | "income">("expense");

  // Filter the visible category cards.
  const [searchTerm, setSearchTerm] = useState("");

  // Store API and validation errors.
  const [error, setError] = useState("");

  // Store category form details.
  const [formData, setFormData] = useState<CreateCategoryInput>({
    name: "",
    type: "expense",
  });

  // Fetch categories from the backend.
  const loadCategories = async () => {
    try {
      const data = await getCategories();

      // Update the category list after the API request completes.
      setCategories(data);
      setError("");
    } catch {
      setError("Failed to load categories.");
    } finally {
      // Stop displaying the loading state.
      setLoading(false);
    }
  };

  useEffect(() => {
    let isActive = true;

    getCategories()
      .then((data) => {
        if (isActive) {
          setCategories(data);
          setError("");
        }
      })
      .catch(() => {
        if (isActive) {
          setError("Failed to load categories.");
        }
      })
      .finally(() => {
        if (isActive) {
          setLoading(false);
        }
      });

    return () => {
      isActive = false;
    };
  }, []);

  // Update form fields when the user enters information.
  function handleChange(
    event: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>
  ) {
    const { name, value } = event.target;

    setFormData((previous) => ({
      ...previous,
      [name]: value,
    }));
  }

  // Open a blank form for creating a category.
  function openCreateForm() {
    setEditingId(null);
    setFormData({
      name: "",
      type: activeTab,
    });
    setError("");
    setShowForm(true);
  }

  // Open the form with an existing personal category.
  function openEditForm(category: Category) {
    setEditingId(category.id);
    setFormData({
      name: category.name,
      type: category.type,
    });
    setError("");
    setShowForm(true);
  }

  // Close the form and reset its state.
  function closeForm() {
    setShowForm(false);
    setEditingId(null);
    setError("");
  }

  // Create a category or rename an existing category.
  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");

    const name = formData.name.trim();

    // Validate the category name.
    if (!name || name.length > 100) {
      setError("Category name must contain between 1 and 100 characters.");
      return;
    }

    setSubmitting(true);

    try {
      if (editingId) {
        // Rename the selected personal category.
        await updateCategory(editingId, { name });
      } else {
        // Create a new personal category.
        await createCategory({
          name,
          type: formData.type,
        });
      }

      // Refresh categories after a successful operation.
      await loadCategories();

      // Close the form.
      closeForm();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not save the category."
      );
    } finally {
      setSubmitting(false);
    }
  }

  // Delete a personal category after confirmation.
  async function handleDelete(id: string) {
    const confirmed = window.confirm(
      "Are you sure you want to delete this category? Categories used by transactions or budgets cannot be deleted."
    );

    if (!confirmed) return;

    setDeletingId(id);
    setError("");

    try {
      await deleteCategory(id);

      // Remove the deleted category from the displayed list.
      setCategories((previous) =>
        previous.filter((category) => category.id !== id)
      );
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not delete the category."
      );
    } finally {
      setDeletingId(null);
    }
  }

  // Display categories matching the selected tab and search term.
  const filteredCategories = categories.filter(
    (category) =>
      category.type === activeTab &&
      category.name.toLowerCase().includes(searchTerm.trim().toLowerCase())
  );

  const expenseCount = categories.filter(
    (category) => category.type === "expense"
  ).length;
  const incomeCount = categories.filter(
    (category) => category.type === "income"
  ).length;

  // Count system-wide and personal categories.
  const systemCount = filteredCategories.filter(
    (category) => category.id && !categoryIsPersonal(category)
  ).length;

  const personalCount = filteredCategories.filter(categoryIsPersonal).length;

  // Display the categories page.
  return (
    <AppShell
      title="Categories"
      description="Organize your income and expenses with categories."
    >
      <div className="mb-7 grid grid-cols-1 gap-4 sm:grid-cols-3">
        <div className="rounded-2xl border border-border bg-card p-5 shadow-sm">
          <div className="flex items-center justify-between">
            <p className="text-sm font-medium text-muted">Total categories</p>
            <span className="rounded-xl bg-primary/10 p-2.5 text-primary">
              <Layers3 className="h-5 w-5" aria-hidden="true" />
            </span>
          </div>
          <p className="mt-4 text-3xl font-semibold tracking-tight text-foreground">
            {categories.length}
          </p>
          <p className="mt-1 text-sm text-muted">Across income and expenses</p>
        </div>

        <div className="rounded-2xl border border-border bg-card p-5 shadow-sm">
          <div className="flex items-center justify-between">
            <p className="text-sm font-medium text-muted">Expense groups</p>
            <span className="rounded-xl bg-warning-surface p-2.5 text-warning">
              <ArrowDownLeft className="h-5 w-5" aria-hidden="true" />
            </span>
          </div>
          <p className="mt-4 text-3xl font-semibold tracking-tight text-foreground">
            {expenseCount}
          </p>
          <p className="mt-1 text-sm text-muted">Organize where money goes</p>
        </div>

        <div className="rounded-2xl border border-border bg-card p-5 shadow-sm">
          <div className="flex items-center justify-between">
            <p className="text-sm font-medium text-muted">Income groups</p>
            <span className="rounded-xl bg-positive-surface p-2.5 text-positive">
              <ArrowUpRight className="h-5 w-5" aria-hidden="true" />
            </span>
          </div>
          <p className="mt-4 text-3xl font-semibold tracking-tight text-foreground">
            {incomeCount}
          </p>
          <p className="mt-1 text-sm text-muted">Track where money comes from</p>
        </div>
      </div>

      {/* Category creation and editing form */}
      {showForm && (
        <form
          onSubmit={handleSubmit}
          className="mb-7 rounded-2xl border border-border bg-card p-6 shadow-sm sm:p-7"
        >
          <div className="mb-6 flex items-start justify-between gap-4">
            <div>
              <p className="text-xs font-semibold uppercase tracking-[0.16em] text-primary">
                {editingId ? "Personal category" : "New category"}
              </p>
              <h2 className="mt-2 text-xl font-semibold text-foreground">
                {editingId ? "Rename category" : "Make it yours"}
              </h2>
              <p className="mt-1 text-sm text-muted">
                Give your transactions a clear place to belong.
              </p>
            </div>
            <button
              type="button"
              onClick={closeForm}
              aria-label="Close category form"
              className="rounded-lg p-2 text-muted transition hover:bg-background hover:text-foreground"
            >
              <span aria-hidden="true" className="text-xl leading-none">×</span>
            </button>
          </div>

          <div className="grid grid-cols-1 gap-6 sm:grid-cols-[minmax(0,1.3fr)_minmax(240px,0.7fr)]">
            {/* Category name */}
            <div>
              <label htmlFor="category-name" className="mb-2 block text-sm font-medium text-foreground">
                Category name
              </label>

              <input
                type="text"
                id="category-name"
                name="name"
                value={formData.name}
                onChange={handleChange}
                placeholder="e.g. Groceries, Salary, Transport"
                maxLength={100}
                required
                autoFocus
                className="w-full rounded-xl border border-border bg-background px-4 py-3.5 text-sm outline-none transition focus:border-primary focus:ring-4 focus:ring-primary/10"
              />
            </div>

            {/* Category type selector */}
            <div>
              <span className="mb-2 block text-sm font-medium text-foreground">
                This category is for
              </span>
              <div className="grid grid-cols-2 gap-2 rounded-xl bg-background p-1.5">
                {(["expense", "income"] as const).map((type) => {
                  const isSelected = formData.type === type;
                  const TypeIcon = type === "expense" ? ArrowDownLeft : ArrowUpRight;

                  return (
                    <button
                      key={type}
                      type="button"
                      onClick={() =>
                        setFormData((previous) => ({ ...previous, type }))
                      }
                      disabled={Boolean(editingId)}
                      aria-pressed={isSelected}
                      className={`flex items-center justify-center gap-2 rounded-lg px-3 py-2.5 text-sm font-medium transition disabled:cursor-not-allowed disabled:opacity-70 ${
                        isSelected
                          ? "bg-card text-foreground shadow-sm"
                          : "text-muted hover:text-foreground"
                      }`}
                    >
                      <TypeIcon
                        className={`h-4 w-4 ${
                          type === "expense" ? "text-warning" : "text-primary"
                        }`}
                        aria-hidden="true"
                      />
                      {type === "expense" ? "Expense" : "Income"}
                    </button>
                  );
                })}
              </div>
            </div>
          </div>

          {error && (
            <p className="mt-4 rounded-lg bg-danger-surface px-4 py-3 text-sm text-danger" role="alert">
              {error}
            </p>
          )}

          <div className="mt-7 flex flex-col-reverse justify-end gap-3 sm:flex-row">
            <button
              type="button"
              onClick={closeForm}
              className="rounded-xl border border-border px-5 py-3 text-sm font-semibold text-muted transition hover:bg-background hover:text-foreground"
            >
              Cancel
            </button>

            <button
              type="submit"
              disabled={submitting}
              className="rounded-xl bg-primary px-6 py-3 text-sm font-semibold text-primary-foreground shadow-sm transition hover:brightness-95 disabled:cursor-not-allowed disabled:opacity-50"
            >
              {submitting
                ? "Saving..."
                : editingId
                  ? "Save Changes"
                  : "Create Category"}
            </button>
          </div>
        </form>
      )}

      <div className="mb-5 flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="text-lg font-semibold text-foreground">Your categories</h2>
          <p className="mt-1 text-sm text-muted">
            {systemCount} defaults · {personalCount} created by you
          </p>
        </div>

        <div className="flex flex-col gap-3 sm:flex-row">
          <label className="relative block sm:w-64">
            <Search
              className="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted"
              aria-hidden="true"
            />
            <input
              type="search"
              value={searchTerm}
              onChange={(event) => setSearchTerm(event.target.value)}
              placeholder="Find a category"
              aria-label="Search categories"
              className="w-full rounded-xl border border-border bg-card py-2.5 pl-10 pr-4 text-sm outline-none transition placeholder:text-muted focus:border-primary focus:ring-4 focus:ring-primary/10"
            />
          </label>

          <button
            type="button"
            onClick={openCreateForm}
            className="inline-flex items-center justify-center gap-2 rounded-xl bg-primary px-4 py-2.5 text-sm font-semibold text-primary-foreground shadow-sm transition hover:brightness-95"
          >
            <Plus className="h-4 w-4" aria-hidden="true" />
            Add category
          </button>
        </div>
      </div>

      <div className="mb-5 flex items-center justify-between gap-4 border-b border-border">
        <div className="flex gap-6">
          {(["expense", "income"] as const).map((type) => {
            const isSelected = activeTab === type;
            const count = type === "expense" ? expenseCount : incomeCount;

            return (
              <button
                key={type}
                type="button"
                onClick={() => setActiveTab(type)}
                aria-pressed={isSelected}
                className={`relative -mb-px flex items-center gap-2 border-b-2 px-1 pb-3 text-sm font-semibold transition ${
                  isSelected
                    ? "border-primary text-primary"
                    : "border-transparent text-muted hover:text-foreground"
                }`}
              >
                {type === "expense" ? "Expenses" : "Income"}
                <span
                  className={`rounded-full px-2 py-0.5 text-xs ${
                    isSelected
                      ? "bg-primary/10 text-primary"
                      : "bg-background text-muted"
                  }`}
                >
                  {count}
                </span>
              </button>
            );
          })}
        </div>
        <span className="hidden pb-3 text-xs text-muted sm:inline">
          System defaults and your own
        </span>
      </div>

      {/* Display loading state */}
      {loading && (
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
          {[0, 1, 2, 3, 4, 5].map((item) => (
            <div
              key={item}
              className="h-24 animate-pulse rounded-2xl border border-border bg-card"
            />
          ))}
        </div>
      )}

      {/* Display errors */}
      {!loading && error && !showForm && (
        <div className="mb-4 rounded-xl border border-danger/20 bg-danger-surface p-4 text-sm text-danger" role="alert">
          {error}
        </div>
      )}

      {/* Display empty state */}
      {!loading && filteredCategories.length === 0 && (
        <div className="rounded-2xl border border-dashed border-border bg-card px-6 py-14 text-center">
          <span className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-primary/10 text-primary">
            <Tag className="h-5 w-5" aria-hidden="true" />
          </span>
          <h3 className="mt-4 text-lg font-semibold text-foreground">
            {searchTerm
              ? "No matching categories"
              : `No ${activeTab} categories yet`}
          </h3>
          <p className="mx-auto mt-2 max-w-sm text-sm leading-6 text-muted">
            {searchTerm
              ? "Try another search, or clear the search field."
              : `Add a personal ${activeTab} category to keep your finances organized.`}
          </p>
        </div>
      )}

      {/* Display categories as cards */}
      {!loading && filteredCategories.length > 0 && (
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
          {filteredCategories.map((category, index) => {
            const isPersonal = categoryIsPersonal(category);
            const tones = [
              "bg-positive-surface text-positive",
              "bg-info-surface text-info",
              "bg-violet-50 text-violet-700 dark:bg-violet-950 dark:text-violet-300",
              "bg-warning-surface text-warning",
              "bg-rose-50 text-rose-700 dark:bg-rose-950 dark:text-rose-300",
            ];
            const tone = tones[index % tones.length];

            return (
              <article
                key={category.id}
                className="group flex min-w-0 items-center gap-3 rounded-2xl border border-border bg-card p-4 shadow-sm transition hover:-translate-y-0.5 hover:border-primary/30 hover:shadow-md sm:p-5"
              >
                <span className={`flex h-11 w-11 shrink-0 items-center justify-center rounded-xl ${tone}`}>
                  <Tag className="h-5 w-5" aria-hidden="true" />
                </span>
                <div className="min-w-0 flex-1">
                  <h3 className="truncate font-semibold text-foreground">
                    {category.name}
                  </h3>
                  <div className="mt-1.5 flex items-center gap-2">
                    <span
                      className={`rounded-full px-2 py-0.5 text-[11px] font-medium ${
                        isPersonal
                          ? "bg-primary/10 text-primary"
                          : "bg-background text-muted"
                      }`}
                    >
                      {isPersonal ? "Yours" : "Default"}
                    </span>
                    <span className="text-xs text-muted">
                      {activeTab === "expense" ? "Expense" : "Income"}
                    </span>
                  </div>
                </div>

                {isPersonal && (
                  <div className="flex shrink-0 items-center gap-1">
                    <button
                      type="button"
                      onClick={() => openEditForm(category)}
                      aria-label={`Edit ${category.name}`}
                      title="Edit category"
                      className="rounded-lg p-2 text-muted transition hover:bg-primary/10 hover:text-primary"
                    >
                      <Pencil className="h-4 w-4" aria-hidden="true" />
                    </button>
                    <button
                      type="button"
                      onClick={() => handleDelete(category.id)}
                      disabled={deletingId === category.id}
                      aria-label={`Delete ${category.name}`}
                      title={deletingId === category.id ? "Deleting..." : "Delete category"}
                      className="rounded-lg p-2 text-muted transition hover:bg-danger-surface hover:text-danger disabled:cursor-not-allowed disabled:opacity-50"
                    >
                      <Trash2 className="h-4 w-4" aria-hidden="true" />
                    </button>
                  </div>
                )}
              </article>
            );
          })}
        </div>
      )}
    </AppShell>
  );
}

// Determine whether a category belongs to the current user.
// System categories have a null user_id in the database, but the API
// currently does not return user_id. See the note below.
// Check whether a category was created by the current user.
function categoryIsPersonal(category: Category): boolean {
  return category.source === "personal";
}
