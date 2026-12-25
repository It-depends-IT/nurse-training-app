import { Alert, Group, Stack, TextInput } from '@mantine/core';
import { useForm } from '@mantine/form';
import { zod4Resolver } from 'mantine-form-zod-resolver';
import { useState } from 'react';
import { Link } from 'react-router';
import { register, resendEmailVerification } from '@/api/auth/auth.ts';
import { httpErrorToHuman } from '@/api/axios.ts';
import Button from '@/elements/buttons/Button.tsx';
import { useTurnstile } from '@/elements/captcha/Turnstile.tsx';
import { formFieldStyles } from '@/elements/input/fieldStyles.ts';
import { registerSchema } from '@/lib/schemas/auth.ts';
import { notify } from '@/lib/notify.ts';
import AuthLayout, { AuthTitle } from '@/pages/auth/AuthLayout.tsx';

export default function Register() {
  const turnstile = useTurnstile();
  const [registeredEmail, setRegisteredEmail] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const form = useForm({
    mode: 'controlled',
    initialValues: { email: '', name_first: '', name_last: '' },
    validate: zod4Resolver(registerSchema),
  });

  const submit = form.onSubmit(async (values) => {
    setLoading(true);
    setError(null);

    try {
      await register(
        {
          email: values.email.trim(),
          name_first: values.name_first.trim() || null,
          name_last: values.name_last.trim() || null,
        },
        await turnstile.getToken(),
      );
      setRegisteredEmail(values.email.trim());
    } catch (err) {
      setError(httpErrorToHuman(err));
    } finally {
      setLoading(false);
    }
  });

  const resend = async () => {
    if (!registeredEmail) return;

    setLoading(true);
    try {
      await resendEmailVerification(registeredEmail, await turnstile.getToken());
      notify.success('We hebben de e-mail opnieuw verstuurd.');
    } catch (err) {
      notify.apiError(err);
    } finally {
      setLoading(false);
    }
  };

  if (registeredEmail) {
    return (
      <AuthLayout title='Controleer je e-mail'>
        <AuthTitle title='Controleer je e-mail' />
        <Stack gap='md'>
          <p>
            We hebben een e-mail gestuurd naar <strong>{registeredEmail}</strong>. Open de link in die e-mail om je
            e-mailadres te bevestigen en een wachtwoord in te stellen. De link is 24 uur geldig.
          </p>
          <p className='text-sm text-ink-secondary'>Geen e-mail ontvangen? Kijk ook in je map met ongewenste e-mail.</p>
          {turnstile.widget}
          <Button variant='secondary' size='lg' fullWidth onClick={resend} loading={loading}>
            Verstuur opnieuw
          </Button>
          <Button component={Link} to='/login' variant='subtle'>
            Terug naar inloggen
          </Button>
        </Stack>
      </AuthLayout>
    );
  }

  return (
    <AuthLayout title='Registreren'>
      <form onSubmit={submit} noValidate>
        <AuthTitle
          title='Registreren'
          description='Gebruik het e-mailadres van je organisatie. Je stelt je wachtwoord in via de bevestigingsmail.'
        />
        <Stack gap={20}>
          {error && (
            <Alert color='red' role='alert'>
              {error}
            </Alert>
          )}
          <Group grow align='flex-start'>
            <TextInput
              label='Voornaam'
              autoComplete='given-name'
              styles={formFieldStyles}
              {...form.getInputProps('name_first')}
            />
            <TextInput
              label='Achternaam'
              autoComplete='family-name'
              styles={formFieldStyles}
              {...form.getInputProps('name_last')}
            />
          </Group>
          <TextInput
            label='E-mailadres'
            placeholder='voorbeeld@umcg.nl'
            type='email'
            autoComplete='email'
            required
            styles={formFieldStyles}
            {...form.getInputProps('email')}
          />
          {turnstile.widget}
          <Button type='submit' size='lg' fullWidth loading={loading}>
            Account aanmaken
          </Button>
          <p className='text-center text-sm text-brand'>
            Heb je al een account?{' '}
            <Link to='/login' className='font-bold underline'>
              Inloggen
            </Link>
          </p>
        </Stack>
      </form>
    </AuthLayout>
  );
}
