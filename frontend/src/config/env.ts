// Environment configuration for the frontend.
// All VITE_* vars are injected at build time by Vite.

export const env = {
  apiBaseUrl: import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080/api/v1',
} as const;

