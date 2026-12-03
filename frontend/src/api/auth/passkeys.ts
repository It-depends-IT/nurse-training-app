import type { LoginResponse, Passkey } from '@/lib/types/api.ts';
import { axiosInstance } from '@/api/axios.ts';

interface BeginPasskeyLoginResponse {
  challenge_token: string;
  options: { publicKey: PublicKeyCredentialRequestOptionsJSON };
}

interface BeginPasskeyRegistrationResponse {
  challenge_token: string;
  options: { publicKey: PublicKeyCredentialCreationOptionsJSON };
}

export async function getPasskeys() {
  const { data } = await axiosInstance.get<Passkey[] | null>('/api/auth/passkeys');
  return data ?? [];
}

export async function deletePasskey(id: string) {
  await axiosInstance.delete(`/api/auth/passkeys/${id}`);
}

/** Signs in with a passkey: asks the backend for a challenge, lets the browser sign it and exchanges it for a token. */
export async function loginWithPasskey(): Promise<LoginResponse> {
  const { data: begin } = await axiosInstance.post<BeginPasskeyLoginResponse>('/api/auth/passkey/login');

  const credential = (await navigator.credentials.get({
    publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(begin.options.publicKey),
  })) as PublicKeyCredential | null;
  if (!credential) throw new Error('Inloggen met passkey is geannuleerd.');

  const { data } = await axiosInstance.post<LoginResponse>('/api/auth/passkey/complete-login', {
    challenge_token: begin.challenge_token,
    credential: credential.toJSON(),
  });
  return data;
}

export async function registerPasskey(name: string, password: string, code: string) {
  const { data: begin } = await axiosInstance.post<BeginPasskeyRegistrationResponse>(
    '/api/auth/passkeys/register/begin',
    { password, code },
  );

  const credential = (await navigator.credentials.create({
    publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(begin.options.publicKey),
  })) as PublicKeyCredential | null;
  if (!credential) throw new Error('Het toevoegen van de passkey is geannuleerd.');

  const { data } = await axiosInstance.post<Passkey>('/api/auth/passkeys/register/finish', {
    challenge_token: begin.challenge_token,
    credential: credential.toJSON(),
    name,
  });
  return data;
}

export function passkeysSupported() {
  return (
    typeof window.PublicKeyCredential !== 'undefined' &&
    typeof PublicKeyCredential.parseRequestOptionsFromJSON === 'function'
  );
}
