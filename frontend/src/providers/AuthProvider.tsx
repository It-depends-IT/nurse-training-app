import { useQueryClient } from '@tanstack/react-query';
import { type ReactNode, use, useCallback, useEffect, useMemo, useState } from 'react';
import { useNavigate } from 'react-router';
import type { CurrentUser, LoginResponse } from '@/lib/types/api.ts';
import { getMe, logout as logoutRequest } from '@/api/auth/auth.ts';
import { getHttpStatus, SESSION_EXPIRED_EVENT } from '@/api/axios.ts';
import ErrorState from '@/elements/feedback/ErrorState.tsx';
import Spinner from '@/elements/feedback/Spinner.tsx';
import { notify } from '@/lib/notify.ts';
import { AuthContext, type AuthContextValue } from '@/providers/contexts/authContext.ts';

export function AuthProvider({ children }: { children: ReactNode }) {
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  const [user, setUser] = useState<CurrentUser | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<unknown>(null);

  const clearSession = useCallback(() => {
    queryClient.clear();
    setUser(null);
  }, [queryClient]);

  // The session cookie is HttpOnly, so asking the backend is the only way to know whether someone is logged in
  const loadUser = useCallback(
    () =>
      getMe()
        .then((currentUser) => {
          setUser(currentUser);
          setLoadError(null);
        })
        .catch((error: unknown) => {
          if (getHttpStatus(error) === 401) clearSession();
          else setLoadError(error);
        })
        .finally(() => setLoading(false)),
    [clearSession],
  );

  useEffect(() => {
    loadUser();
  }, [loadUser]);

  useEffect(() => {
    const onExpired = () => {
      if (!user) return;

      clearSession();
      notify.error('Je sessie is verlopen. Log opnieuw in.');
      navigate('/login');
    };

    window.addEventListener(SESSION_EXPIRED_EVENT, onExpired);
    return () => window.removeEventListener(SESSION_EXPIRED_EVENT, onExpired);
  }, [user, clearSession, navigate]);

  const completeLogin = useCallback(
    async (response: LoginResponse) => {
      queryClient.clear();
      setUser(response.user ?? (await getMe()));
    },
    [queryClient],
  );

  const logout = useCallback(async () => {
    try {
      await logoutRequest();
    } catch (error) {
      // Only the backend can delete the session cookie: without its answer the user is still logged in
      if (getHttpStatus(error) !== 401) {
        notify.apiError(error);
        return;
      }
    }

    clearSession();
    navigate('/login');
  }, [clearSession, navigate]);

  const value = useMemo<AuthContextValue>(
    () => ({ user, completeLogin, refreshUser: loadUser, logout }),
    [user, completeLogin, loadUser, logout],
  );

  if (loading) return <Spinner.Centered />;

  if (loadError) {
    return (
      <ErrorState
        error={loadError}
        title='Kan je account niet laden'
        onRetry={() => {
          setLoading(true);
          loadUser();
        }}
      />
    );
  }

  return <AuthContext value={value}>{children}</AuthContext>;
}

export function useAuth() {
  const context = use(AuthContext);
  if (!context) throw new Error('useAuth must be used within an AuthProvider');

  return context;
}

/** The logged in user, for pages behind the AuthenticatedGuard. */
export function useCurrentUser() {
  const { user } = useAuth();
  if (!user) throw new Error('useCurrentUser must be used behind the AuthenticatedGuard');

  return user;
}
