import axios, { type AxiosInstance } from 'axios';
import type { ProblemDetails } from '@/lib/types/api.ts';
import { getSessionToken } from '@/lib/auth/session.ts';
import { translateErrorMessage } from '@/lib/format/errorMessages.ts';

export const SESSION_EXPIRED_EVENT = 'nta:session-expired';

export const axiosInstance: AxiosInstance = axios.create({
  headers: {
    'Content-Type': 'application/json',
  },
});

axiosInstance.interceptors.request.use((config) => {
  const token = getSessionToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }

  return config;
});

axiosInstance.interceptors.response.use(
  (response) => response,
  async (error) => {
    // With `responseType: 'blob'` the problem details arrive as a Blob
    if (error.response?.data instanceof Blob) {
      try {
        const text = await error.response.data.text();
        error.response.data = text ? JSON.parse(text) : null;
      } catch {
        // not JSON, keep the blob
      }
    }

    // A 401 outside of the login flow means the token was revoked or expired
    const url: string = error.config?.url ?? '';
    const isLoginFlow = /^\/api\/auth\/(login|passkey|register|password|email)/.test(url);
    if (error.response?.status === 401 && getSessionToken() && !isLoginFlow) {
      window.dispatchEvent(new Event(SESSION_EXPIRED_EVENT));
    }

    return Promise.reject(error);
  },
);

/** Header carrying the Cloudflare Turnstile token, required by the public auth endpoints. */
export function turnstileHeaders(token: string) {
  return { headers: { 'X-Turnstile-Token': token } };
}

const STATUS_MESSAGES: Record<number, string> = {
  400: 'De beveiligingscontrole is mislukt. Probeer het opnieuw.',
  401: 'Je bent niet (meer) ingelogd.',
  403: 'Je hebt geen toegang tot deze actie.',
  404: 'Niet gevonden.',
  409: 'Dit conflicteert met de huidige gegevens.',
  422: 'Controleer de ingevulde gegevens.',
  429: 'Te veel pogingen. Wacht even en probeer het opnieuw.',
  503: 'De dienst is tijdelijk niet beschikbaar. Probeer het later opnieuw.',
};

/**
 * Converts an error into a message for the user. Shows the problem detail the backend sent when there
 * is one (they are written for clients), and falls back to a Dutch message per status code.
 */
export function httpErrorToHuman(error: unknown): string {
  if (axios.isAxiosError(error)) {
    if (!error.response) {
      return 'Geen verbinding met de server. Controleer je internetverbinding.';
    }

    const data = error.response.data as ProblemDetails | undefined;
    const detail = data?.detail ? translateErrorMessage(data.detail) : null;
    if (detail) return detail;

    // Huma validation errors (422) name the offending field
    const fieldErrors = data?.errors?.map((field) => field.message).filter(Boolean);
    if (error.response.status === 422 && fieldErrors?.length) {
      return `${STATUS_MESSAGES[422]} (${fieldErrors.join(', ')})`;
    }

    const fallback = STATUS_MESSAGES[error.response.status];
    return fallback ?? 'Er ging iets mis. Probeer het later opnieuw.';
  }

  if (error instanceof Error) return error.message;
  return String(error);
}

export function getHttpStatus(error: unknown): number | null {
  return axios.isAxiosError(error) ? (error.response?.status ?? null) : null;
}
