import { Alert, PasswordInput, Stack } from '@mantine/core';
import { useForm } from '@mantine/form';
import { zod4Resolver } from 'mantine-form-zod-resolver';
import { useState } from 'react';
import { httpErrorToHuman } from '@/api/axios.ts';
import Button from '@/elements/buttons/Button.tsx';
import { useTurnstile } from '@/elements/captcha/Turnstile.tsx';
import { formFieldStyles } from '@/elements/input/fieldStyles.ts';
import { newPasswordSchema } from '@/lib/schemas/auth.ts';

interface SetPasswordFormProps {
  submitLabel: string;
  onSubmit: (password: string, confirmation: string, turnstileToken: string) => Promise<void>;
}

/** New password + confirmation, shared by "verify email" and "reset password". */
export default function SetPasswordForm({ submitLabel, onSubmit }: SetPasswordFormProps) {
  const turnstile = useTurnstile();
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const form = useForm({
    mode: 'controlled',
    initialValues: { password: '', password_confirmation: '' },
    validate: zod4Resolver(newPasswordSchema),
  });

  const submit = form.onSubmit(async (values) => {
    setLoading(true);
    setError(null);

    try {
      await onSubmit(values.password, values.password_confirmation, await turnstile.getToken());
    } catch (err) {
      setError(httpErrorToHuman(err));
    } finally {
      setLoading(false);
    }
  });

  return (
    <form onSubmit={submit} noValidate>
      <Stack gap={20}>
        {error && (
          <Alert color='red' role='alert'>
            {error}
          </Alert>
        )}
        <PasswordInput
          label='Nieuw wachtwoord'
          description='Minimaal 8 tekens.'
          autoComplete='new-password'
          styles={formFieldStyles}
          {...form.getInputProps('password')}
        />
        <PasswordInput
          label='Herhaal wachtwoord'
          autoComplete='new-password'
          styles={formFieldStyles}
          {...form.getInputProps('password_confirmation')}
        />
        {turnstile.widget}
        <Button type='submit' size='lg' fullWidth loading={loading}>
          {submitLabel}
        </Button>
      </Stack>
    </form>
  );
}
