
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

  // Display only categories matching the selected tab.
  const filteredCategories = categories.filter(
    (category) => category.type === activeTab
  );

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
      {/* Category summary cards */}
      <div className="mb-6 grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div className="rounded-xl border border-border bg-card p-5">
          <p className="text-sm text-muted">System categories</p>
          <p className="mt-2 text-2xl font-semibold text-foreground">
            {systemCount}
          </p>
          <p className="mt-1 text-xs text-muted">
            Default categories provided by SpendWise
          </p>
        </div>

        <div className="rounded-xl border border-border bg-card p-5">
          <p className="text-sm text-muted">My categories</p>
          <p className="mt-2 text-2xl font-semibold text-foreground">
            {personalCount}
          </p>
          <p className="mt-1 text-xs text-muted">
            Categories created by you
          </p>
        </div>
      </div>

      {/* Category tabs and create action */}
      <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
        <div className="flex rounded-lg border border-border bg-card p-1">
          <button
            type="button"
            onClick={() => setActiveTab("expense")}
            className={`rounded-md px-5 py-2 text-sm font-medium transition ${
              activeTab === "expense"
                ? "bg-primary text-white"
                : "text-muted hover:text-foreground"
            }`}
          >
            Expenses
          </button>

          <button
            type="button"
            onClick={() => setActiveTab("income")}
            className={`rounded-md px-5 py-2 text-sm font-medium transition ${
              activeTab === "income"
                ? "bg-primary text-white"
                : "text-muted hover:text-foreground"
            }`}
          >
            Income
          </button>
        </div>

        <button
          type="button"
          onClick={openCreateForm}
          className="rounded-lg bg-primary px-5 py-3 text-sm font-semibold text-white transition hover:opacity-90"
        >
          + Add Category
        </button>
      </div>

      {/* Category creation and editing form */}
      {showForm && (
        <form
          onSubmit={handleSubmit}
          className="mb-6 rounded-xl border border-border bg-card p-6"
        >
          <h2 className="mb-5 text-lg font-semibold text-foreground">
            {editingId ? "Edit Category" : "Create a New Category"}
          </h2>

          <div className="grid grid-cols-1 gap-5 sm:grid-cols-2">
            {/* Category name */}
            <div>
              <label className="mb-2 block text-sm font-medium">
                Category name
              </label>

              <input
                type="text"
                name="name"
                value={formData.name}
                onChange={handleChange}
                placeholder="e.g. Groceries"
                maxLength={100}
                required
                className="w-full rounded-lg border border-border bg-background px-4 py-3 text-sm outline-none focus:border-primary"
              />
            </div>

            {/* Category type */}
            <div>
              <label className="mb-2 block text-sm font-medium">
                Category type
              </label>

              <select
                name="type"
                value={formData.type}
                onChange={handleChange}
                disabled={Boolean(editingId)}
                className="w-full rounded-lg border border-border bg-background px-4 py-3 text-sm outline-none focus:border-primary disabled:opacity-60"
              >
                <option value="expense">Expense</option>
                <option value="income">Income</option>
              </select>
            </div>
          </div>

          {error && (
            <p className="mt-4 text-sm text-red-600">{error}</p>
          )}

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
                  : "Create Category"}
            </button>
          </div>
        </form>
      )}

      {/* Display loading state */}
      {loading && (
        <p className="text-sm text-muted">Loading categories...</p>
      )}

      {/* Display errors */}
      {!loading && error && !showForm && (
        <div className="mb-4 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700">
          {error}
        </div>
      )}

      {/* Display empty state */}
      {!loading && filteredCategories.length === 0 && (
        <div className="rounded-xl border border-border bg-card p-8 text-center">
          <h2 className="text-lg font-semibold text-foreground">
            No {activeTab} categories found
          </h2>

          <p className="mt-2 text-sm text-muted">
            Create a custom category to organize your {activeTab}s.
          </p>
        </div>
      )}

      {/* Display the categories table */}
      {!loading && filteredCategories.length > 0 && (
        <div className="overflow-hidden rounded-xl border border-border bg-card">
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="border-b border-border bg-background text-muted">
                <tr>
                  <th className="px-5 py-4 font-medium">Category name</th>
                  <th className="px-5 py-4 font-medium">Type</th>
                  <th className="px-5 py-4 font-medium">Category source</th>
                  <th className="px-5 py-4 text-center font-medium">
                    Actions
                  </th>
                </tr>
              </thead>

              <tbody>
                {filteredCategories.map((category) => (
                  <tr
                    key={category.id}
                    className="border-b border-border last:border-0"
                  >
                    <td className="px-5 py-4 font-medium text-foreground">
                      {category.name}
                    </td>

                    <td className="px-5 py-4 capitalize text-muted">
                      {category.type}
                    </td>

                    <td className="px-5 py-4">
                      {categoryIsPersonal(category) ? (
                        <span className="rounded-full bg-primary/10 px-3 py-1 text-xs font-medium text-primary">
                          Personal
                        </span>
                      ) : (
                        <span className="rounded-full bg-background px-3 py-1 text-xs font-medium text-muted">
                          System
                        </span>
                      )}
                    </td>

                    {/* Only personal categories can be modified. */}
                    <td className="px-5 py-4">
                      {categoryIsPersonal(category) ? (
                        <div className="flex justify-center gap-3">
                          <button
                            type="button"
                            onClick={() => openEditForm(category)}
                            className="font-medium text-primary hover:underline"
                          >
                            Edit
                          </button>

                          <button
                            type="button"
                            onClick={() => handleDelete(category.id)}
                            disabled={deletingId === category.id}
                            className="font-medium text-red-600 hover:underline disabled:opacity-50"
                          >
                            {deletingId === category.id
                              ? "Deleting..."
                              : "Delete"}
                          </button>
                        </div>
                      ) : (
                        <span className="text-center text-xs text-muted">
                          Default category
                        </span>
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

// Determine whether a category belongs to the current user.
// System categories have a null user_id in the database, but the API
// currently does not return user_id. See the note below.
// Check whether a category was created by the current user.
function categoryIsPersonal(category: Category): boolean {
  return category.source === "personal";
}
