import { apiRequest } from "@/lib/api";

export interface Budget {
  id: string;
  category_id: string | null;
  category_name: string;
  amount: string;
  period_start: string;
  period_end: string;
  created_at: string;
  spent: string;
}

export interface BudgetInput {
  category_id: string | null;
  amount: string;
  period_start: string;
  period_end: string;
}

export async function getBudgets(): Promise<Budget[]> {
  return apiRequest<Budget[]>("/api/budgets");
}

export async function getBudgetById(id: string): Promise<Budget> {
  return apiRequest<Budget>(`/api/budgets/${id}`);
}

export async function createBudget(budget: BudgetInput): Promise<Budget> {
  return apiRequest<Budget>("/api/budgets", {
    method: "POST",
    body: JSON.stringify(budget),
  });
}

export async function updateBudget(
  id: string,
  budget: BudgetInput
): Promise<Budget> {
  return apiRequest<Budget>(`/api/budgets/${id}`, {
    method: "PUT",
    body: JSON.stringify(budget),
  });
}

export async function deleteBudget(id: string): Promise<void> {
  await apiRequest<void>(`/api/budgets/${id}`, {
    method: "DELETE",
  });
}
