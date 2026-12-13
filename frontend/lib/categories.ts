
import { apiRequest } from "@/lib/api";

// Define the structure of a category returned by the backend.
export interface Category {
  id: string;
  name: string;
  type: "income" | "expense";
  created_at: string;
}

export interface Category {
  id: string;
  name: string;
  type: "income" | "expense";
  created_at: string;
  source: "system" | "personal";
}

// Define the data required to create a category.
export interface CreateCategoryInput {
  name: string;
  type: "income" | "expense";
}

// Define the data required to rename a category.
export interface UpdateCategoryInput {
  name: string;
}

// Retrieve system-wide and user-created categories.
export async function getCategories(): Promise<Category[]> {
  const data = await apiRequest<{ categories: Category[] }>("/api/categories");
  return data.categories;
}

// Create a new personal category.
export async function createCategory(
  input: CreateCategoryInput
): Promise<Category> {
  const data = await apiRequest<{ category: Category }>("/api/categories", {
    method: "POST",
    body: JSON.stringify(input),
  });

  return data.category;
}

// Rename an existing personal category.
export async function updateCategory(
  id: string,
  input: UpdateCategoryInput
): Promise<Category> {
  const data = await apiRequest<{ category: Category }>(
    `/api/categories/${id}`,
    {
      method: "PUT",
      body: JSON.stringify(input),
    }
  );

  return data.category;
}

// Delete an existing personal category.
export async function deleteCategory(id: string): Promise<void> {
  await apiRequest<void>(`/api/categories/${id}`, {
    method: "DELETE",
  });
}
