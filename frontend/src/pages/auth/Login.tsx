import { Alert, PasswordInput, PinInput, Stack, TextInput } from '@mantine/core';
import { useForm } from '@mantine/form';
import { IconKey } from '@tabler/icons-react';
import { zod4Resolver } from 'mantine-form-zod-resolver';
import { useState } from 'react';
import { Link } from 'react-router';
import type { LoginResponse } from '@/lib/types/api.ts';
import { login, loginTwoFactor } from '@/api/auth/auth.ts';
import { loginWithPasskey, passkeysSupported } from '@/api/auth/passkeys.ts';
import { httpErrorToHuman } from '@/api/axios.ts';
import Button from '@/elements/buttons/Button.tsx';
import { useTurnstile } from '@/elements/captcha/Turnstile.tsx';
import { formFieldStyles } from '@/elements/input/fieldStyles.ts';
import { loginSchema, twoFactorSchema } from '@/lib/schemas/auth.ts';
import AuthLayout, { AuthTitle } from '@/pages/auth/AuthLayout.tsx';
import { useAuth } from '@/providers/AuthProvider.tsx';

export default function Login() {
  const { completeLogin } = useAuth();
  const turnstile = useTurnstile();
  const [challengeToken, setChallengeToken] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const credentials = useForm({
    mode: 'controlled',
    initialValues: { email: '', password: '' },
    validate: zod4Resolver(loginSchema),
  });
  const twoFactor = useForm({
    mode: 'controlled',
    initialValues: { code: '' },
    validate: zod4Resolver(twoFactorSchema),
  });

  const run = async (request: () => Promise<LoginResponse>) => {
    setLoading(true);
    setError(null);

    try {
      const response = await request();
      if (response.two_factor_required && response.challenge_token) {
        setChallengeToken(response.challenge_token);
        return;
      }

      await completeLogin(response);
    } catch (err) {
      setError(httpErrorToHuman(err));
    } finally {
      setLoading(false);
    }
  };

  const submitCredentials = credentials.onSubmit(({ email, password }) =>
    run(async () => login(email.trim(), password, await turnstile.getToken())),
  );

  const submitCode = twoFactor.onSubmit(({ code }) =>
    run(async () => loginTwoFactor(challengeToken!, code, await turnstile.getToken())),
  );

  return (
    <AuthLayout title='Inloggen'>
      {challengeToken ? (
        <form onSubmit={submitCode} noValidate>
          <AuthTitle title='Verificatiecode' description='Vul de 6-cijferige code uit je authenticator-app in.' />
          <Stack gap='lg'>
            {error && (
              <Alert color='red' role='alert'>
                {error}
              </Alert>
            )}
            <PinInput
              length={6}
              type='number'
              oneTimeCode
              autoFocus
              size='lg'
              aria-label='Verificatiecode'
              {...twoFactor.getInputProps('code')}
            />
            {twoFactor.errors.code && <p className='text-sm text-danger'>{twoFactor.errors.code}</p>}
            {turnstile.widget}
            <Button type='submit' size='lg' fullWidth loading={loading}>
              Bevestigen
            </Button>
            <Button
              variant='subtle'
              onClick={() => {
                setChallengeToken(null);
                twoFactor.reset();
                setError(null);
              }}
            >
              Terug
            </Button>
          </Stack>
        </form>
      ) : (
        <form onSubmit={submitCredentials} noValidate>
          <AuthTitle title='Inloggen' description='Log in om verder te gaan.' />
          <Stack gap={20}>
            {error && (
              <Alert color='red' role='alert'>
                {error}
              </Alert>
            )}
            <TextInput
              label='E-mailadres'
              placeholder='voorbeeld@umcg.nl'
              type='email'
              autoComplete='username webauthn'
              styles={formFieldStyles}
              {...credentials.getInputProps('email')}
            />
            <div>
              <PasswordInput
                label='Wachtwoord'
                autoComplete='current-password'
                styles={formFieldStyles}
                {...credentials.getInputProps('password')}
              />
              <div className='mt-1 flex justify-end'>
                <Link to='/forgot-password' className='py-2 text-[13px] leading-[18px] font-bold text-brand underline'>
                  Wachtwoord vergeten?
                </Link>
              </div>
            </div>
          </Stack>

          <Stack gap={12} mt='lg'>
            {turnstile.widget}
            <Button type='submit' size='lg' fullWidth loading={loading}>
              Inloggen
            </Button>
            {passkeysSupported() && (
              <Button
                variant='secondary'
                size='lg'
                fullWidth
                leftSection={<IconKey size={18} aria-hidden />}
                disabled={loading}
                onClick={() => run(() => loginWithPasskey(turnstile.getToken))}
              >
                Inloggen met passkey
              </Button>
            )}
            <p className='py-3 text-center text-sm text-brand'>
              Nog geen account?{' '}
              <Link to='/register' className='font-bold underline'>
                Registreren
              </Link>
            </p>
          </Stack>
        </form>
      )}
    </AuthLayout>
  );
}
