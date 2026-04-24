import axios, { AxiosError } from 'axios';
import { env } from '../config/env';
import { getToken } from '../auth/auth';

export const apiClient = axios.create({
  baseURL: env.apiBaseUrl,
  timeout: 30_000,
});

// Inject auth header on every request.
apiClient.interceptors.request.use((config) => {
  const token = getToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// ─── Error mapping ────────────────────────────────────────────────────────────

export interface ApiError {
  code: string;
  message: string;
  details?: unknown;
  correlationId?: string;
  httpStatus: number;
}

export function isApiError(err: unknown): err is ApiError {
  return typeof err === 'object' && err !== null && 'code' in err && 'httpStatus' in err;
}

export function parseApiError(err: unknown): ApiError {
  if (axios.isAxiosError(err)) {
    const ae = err as AxiosError<{ error?: { code: string; message: string; details?: unknown; correlationId?: string } }>;
    const data = ae.response?.data?.error;
    return {
      code: data?.code ?? 'UNKNOWN',
      message: data?.message ?? ae.message ?? 'An unexpected error occurred',
      details: data?.details,
      correlationId: data?.correlationId,
      httpStatus: ae.response?.status ?? 0,
    };
  }
  return { code: 'UNKNOWN', message: 'An unexpected error occurred', httpStatus: 0 };
}

