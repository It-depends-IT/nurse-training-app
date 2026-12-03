import { useState } from 'react';
import { Link, useSearchParams } from 'react-router';
import { resetPassword } from '@/api/auth/auth.ts';
import Button from '@/elements/buttons/Button.tsx';
import AuthLayout, { AuthTitle } from '@/pages/auth/AuthLayout.tsx';
import SetPasswordForm from '@/pages/auth/SetPasswordForm.tsx';

export default function ResetPassword() {
  const [params] = useSearchParams();
  const token = params.get('token');
  const [done, setDone] = useState(false);

  return (
    <AuthLayout title='Nieuw wachtwoord'>
      {!token ? (
        <>
          <AuthTitle title='Ongeldige link' description='Deze link is onvolledig. Vraag een nieuwe herstellink aan.' />
          <Button component={Link} to='/forgot-password' size='lg' fullWidth>
            Nieuwe link aanvragen
          </Button>
        </>
      ) : done ? (
        <>
          <AuthTitle title='Wachtwoord gewijzigd' description='Je kunt nu inloggen met je nieuwe wachtwoord.' />
          <Button component={Link} to='/login' size='lg' fullWidth>
            Inloggen
          </Button>
        </>
      ) : (
        <>
          <AuthTitle
            title='Nieuw wachtwoord'
            description='Na het wijzigen word je op al je apparaten uitgelogd.'
          />
          <SetPasswordForm
            submitLabel='Wachtwoord wijzigen'
            onSubmit={async (password, confirmation, turnstileToken) => {
              await resetPassword(token, password, confirmation, turnstileToken);
              setDone(true);
            }}
          />
        </>
      )}
    </AuthLayout>
  );
}
