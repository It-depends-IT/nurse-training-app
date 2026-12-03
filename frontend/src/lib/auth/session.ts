const TOKEN_KEY = 'nta.session';

interface StoredSession {
  token: string;
  expiresAt: string | null;
}

function read(): StoredSession | null {
  try {
    const raw = localStorage.getItem(TOKEN_KEY);
    if (!raw) return null;

    const session = JSON.parse(raw) as StoredSession;
    if (session.expiresAt && new Date(session.expiresAt).getTime() <= Date.now()) {
      localStorage.removeItem(TOKEN_KEY);
      return null;
    }

    return session;
  } catch {
    return null;
  }
}

export function getSessionToken(): string | null {
  return read()?.token ?? null;
}

export function setSessionToken(token: string, expiresAt: string | null | undefined) {
  localStorage.setItem(TOKEN_KEY, JSON.stringify({ token, expiresAt: expiresAt ?? null } satisfies StoredSession));
}

export function clearSessionToken() {
  localStorage.removeItem(TOKEN_KEY);
}
