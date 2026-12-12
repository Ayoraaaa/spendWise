
import { apiRequest } from "@/lib/api";

// Define the structure of a category returned by the backend.
export interface Category {
  id: string;
  name: string;
  type: "income" | "expense";
  created_at: string;
}

// Retrieve all system-wide and user-created categories.
export async function getCategories(): Promise<Category[]> {
  const data = await apiRequest<{ categories: Category[] }>(
    "/api/categories"
  );

  return data.categories;
}
