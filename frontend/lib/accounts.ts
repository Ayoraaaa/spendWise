// Import the reusable API request function.
import { apiRequest } from "@/lib/api";

// Define the structure of an account returned by the backend.
export interface Account {
  id: string;
  name: string;
  account_type: string;
  currency: string;
  initial_balance: number;
}

// Define the structure required when creating an account.
export interface CreateAccountInput {
  name: string;
  account_type: string;
  currency: string;
  initial_balance: string;
}

// Retrieve all accounts belonging to the logged-in user.
export async function getAccounts(): Promise<Account[]> {
  const data = await apiRequest<{ accounts: Account[] }>("/api/accounts");

  return data.accounts;
}

// Create a new account.
export async function createAccount(
  account: CreateAccountInput
): Promise<Account> {
  const data = await apiRequest<{ account: Account }>("/api/accounts", {
    method: "POST",
    body: JSON.stringify(account),
  });

  return data.account;
}

// Update an existing account.
export async function updateAccount(
  id: string,
  account: CreateAccountInput
): Promise<Account> {
  const data = await apiRequest<{ account: Account }>(
    `/api/accounts/${id}`,
    {
      method: "PUT",
      body: JSON.stringify(account),
    }
  );

  return data.account;
}

// Delete an existing account.
export async function deleteAccount(id: string): Promise<void> {
  await apiRequest<void>(`/api/accounts/${id}`, {
    method: "DELETE",
  });
}