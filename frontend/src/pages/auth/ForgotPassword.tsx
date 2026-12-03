import { Alert, Stack, TextInput } from '@mantine/core';
import { useForm } from '@mantine/form';
import { zod4Resolver } from 'mantine-form-zod-resolver';
import { useState } from 'react';
import { Link } from 'react-router';
import { forgotPassword } from '@/api/auth/auth.ts';
import { httpErrorToHuman } from '@/api/axios.ts';
import Button from '@/elements/buttons/Button.tsx';
import { useTurnstile } from '@/elements/captcha/Turnstile.tsx';
import { formFieldStyles } from '@/elements/input/fieldStyles.ts';
import { emailSchema } from '@/lib/schemas/auth.ts';
import AuthLayout, { AuthTitle } from '@/pages/auth/AuthLayout.tsx';

export default function ForgotPassword() {
  const turnstile = useTurnstile();
  const [sent, setSent] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const form = useForm({ mode: 'controlled', initialValues: { email: '' }, validate: zod4Resolver(emailSchema) });

  const submit = form.onSubmit(async ({ email }) => {
    setLoading(true);
    setError(null);

    try {
      await forgotPassword(email.trim(), await turnstile.getToken());
      setSent(true);
    } catch (err) {
      setError(httpErrorToHuman(err));
    } finally {
      setLoading(false);
    }
  });

  return (
    <AuthLayout title='Wachtwoord vergeten'>
      {sent ? (
        <Stack gap='md'>
          <AuthTitle title='Controleer je e-mail' />
          <p>
            Als er een account bij dit e-mailadres hoort, hebben we een link gestuurd om een nieuw wachtwoord in te
            stellen. De link is 1 uur geldig.
          </p>
          <Button component={Link} to='/login' size='lg' fullWidth>
            Terug naar inloggen
          </Button>
        </Stack>
      ) : (
        <form onSubmit={submit} noValidate>
          <AuthTitle
            title='Wachtwoord vergeten'
            description='Vul je e-mailadres in. Je ontvangt een link om een nieuw wachtwoord in te stellen.'
          />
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
              autoComplete='email'
              styles={formFieldStyles}
              {...form.getInputProps('email')}
            />
            {turnstile.widget}
            <Button type='submit' size='lg' fullWidth loading={loading}>
              Verstuur link
            </Button>
            <Button component={Link} to='/login' variant='subtle'>
              Terug naar inloggen
            </Button>
          </Stack>
        </form>
      )}
    </AuthLayout>
  );
}
