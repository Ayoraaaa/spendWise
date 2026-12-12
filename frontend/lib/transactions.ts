
import { apiRequest } from "@/lib/api";

// Represents one transaction returned by the backend.
export interface Transaction {
  id: string;
  account_id: string;
  category_id: string;
  type: "income" | "expense";
  amount: string;
  description: string;
  transaction_date: string;
  created_at?: string;
  updated_at?: string;
}

// Represents the information required to create or update a transaction.
export interface TransactionInput {
  account_id: string;
  category_id: string;
  type: "income" | "expense";
  amount: string;
  description: string;
  transaction_date: string;
}

// Retrieve all transactions belonging to the logged-in user.
export async function getTransactions(): Promise<Transaction[]> {
  return apiRequest<Transaction[]>("/api/transactions");
}

// Create a new transaction.
export async function createTransaction(
  transaction: TransactionInput
): Promise<Transaction> {
  return apiRequest<Transaction>("/api/transactions", {
    method: "POST",
    body: JSON.stringify(transaction),
  });
}

// Retrieve one transaction using its ID.
export async function getTransactionById(
  id: string
): Promise<Transaction> {
  return apiRequest<Transaction>(`/api/transactions/${id}`);
}

// Update an existing transaction.
export async function updateTransaction(
  id: string,
  transaction: TransactionInput
): Promise<Transaction> {
  return apiRequest<Transaction>(`/api/transactions/${id}`, {
    method: "PUT",
    body: JSON.stringify(transaction),
  });
}

// Delete a transaction.
export async function deleteTransaction(id: string): Promise<void> {
  await apiRequest<void>(`/api/transactions/${id}`, {
    method: "DELETE",
  });
}
