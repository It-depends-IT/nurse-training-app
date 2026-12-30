import { createContext } from 'react';
import type { CurrentUser, LoginResponse } from '@/lib/types/api.ts';

export interface AuthContextValue {
  user: CurrentUser | null;
  /** Stores the token of a completed login and loads the user. */
  completeLogin: (response: LoginResponse) => Promise<void>;
  refreshUser: () => Promise<void>;
  logout: () => Promise<void>;
}

export const AuthContext = createContext<AuthContextValue | null>(null);
