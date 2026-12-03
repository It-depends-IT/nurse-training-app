import type { CurrentUser, LoginResponse, TotpSetup, User } from '@/lib/types/api.ts';
import { axiosInstance, turnstileHeaders } from '@/api/axios.ts';

export async function login(email: string, password: string, turnstileToken: string): Promise<LoginResponse> {
  const { data } = await axiosInstance.post<LoginResponse>(
    '/api/auth/login',
    { email, password },
    turnstileHeaders(turnstileToken),
  );
  return data;
}

export async function loginTwoFactor(challengeToken: string, code: string, turnstileToken: string) {
  const { data } = await axiosInstance.post<LoginResponse>(
    '/api/auth/login/2fa',
    { challenge_token: challengeToken, code },
    turnstileHeaders(turnstileToken),
  );
  return data;
}

export async function logout() {
  await axiosInstance.post('/api/auth/logout');
}

export async function getMe() {
  const { data } = await axiosInstance.get<CurrentUser>('/api/auth/me');
  return data;
}

export interface RegisterData {
  email: string;
  name_first: string | null;
  name_last: string | null;
}

export async function register(body: RegisterData, turnstileToken: string) {
  const { data } = await axiosInstance.post<User>('/api/auth/register', body, turnstileHeaders(turnstileToken));
  return data;
}

export async function verifyEmail(token: string, password: string, passwordConfirmation: string, turnstileToken: string) {
  await axiosInstance.post(
    '/api/auth/email/verify',
    { token, password, password_confirmation: passwordConfirmation },
    turnstileHeaders(turnstileToken),
  );
}

export async function resendEmailVerification(email: string, turnstileToken: string) {
  await axiosInstance.post('/api/auth/email/resend', { email }, turnstileHeaders(turnstileToken));
}

export async function forgotPassword(email: string, turnstileToken: string) {
  await axiosInstance.post('/api/auth/password/forgot', { email }, turnstileHeaders(turnstileToken));
}

export async function resetPassword(token: string, password: string, passwordConfirmation: string, turnstileToken: string) {
  await axiosInstance.post(
    '/api/auth/password/reset',
    { token, password, password_confirmation: passwordConfirmation },
    turnstileHeaders(turnstileToken),
  );
}

export async function setupTwoFactor() {
  const { data } = await axiosInstance.post<TotpSetup>('/api/auth/2fa/setup');
  return data;
}

export async function enableTwoFactor(code: string) {
  await axiosInstance.post('/api/auth/2fa/enable', { code });
}

export async function disableTwoFactor(code: string) {
  await axiosInstance.post('/api/auth/2fa/disable', { code });
}
