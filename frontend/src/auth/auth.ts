// Auth state management — stores the JWT token in memory + localStorage.

const TOKEN_KEY = 'dms_token';

let _token: string | null = localStorage.getItem(TOKEN_KEY);

export function getToken(): string | null {
  return _token;
}

export function setToken(token: string): void {
  _token = token;
  localStorage.setItem(TOKEN_KEY, token);
}

export function clearToken(): void {
  _token = null;
  localStorage.removeItem(TOKEN_KEY);
}

export function isAuthenticated(): boolean {
  return !!_token;
}

// Dev sign-in helper — calls POST /auth/session with dev credentials.
import { apiClient } from '../api/client';

export interface DevSignInParams {
  tenantId: string;
  userId: string;
  roles: string[];
}

export async function devSignIn(params: DevSignInParams): Promise<string> {
  const response = await apiClient.post<{ data: { token: string } }>('/auth/session', params);
  const token = response.data.data.token;
  setToken(token);
  return token;
}

export async function signOut(): Promise<void> {
  try {
    await apiClient.delete('/auth/session');
  } finally {
    clearToken();
  }
}

