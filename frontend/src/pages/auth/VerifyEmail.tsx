import { useState } from 'react';
import { Link, useSearchParams } from 'react-router';
import { verifyEmail } from '@/api/auth/auth.ts';
import Button from '@/elements/buttons/Button.tsx';
import AuthLayout, { AuthTitle } from '@/pages/auth/AuthLayout.tsx';
import SetPasswordForm from '@/pages/auth/SetPasswordForm.tsx';

export default function VerifyEmail() {
  const [params] = useSearchParams();
  const token = params.get('token');
  const [done, setDone] = useState(false);

  return (
    <AuthLayout title='E-mailadres bevestigen'>
      {!token ? (
        <>
          <AuthTitle
            title='Ongeldige link'
            description='Deze link is onvolledig. Open de link uit de e-mail opnieuw of registreer je opnieuw.'
          />
          <Button component={Link} to='/register' size='lg' fullWidth>
            Naar registreren
          </Button>
        </>
      ) : done ? (
        <>
          <AuthTitle title='Account geactiveerd' description='Je e-mailadres is bevestigd. Je kunt nu inloggen.' />
          <Button component={Link} to='/login' size='lg' fullWidth>
            Inloggen
          </Button>
        </>
      ) : (
        <>
          <AuthTitle
            title='Welkom!'
            description='Bevestig je e-mailadres door een wachtwoord voor je account te kiezen.'
          />
          <SetPasswordForm
            submitLabel='Account activeren'
            onSubmit={async (password, confirmation, turnstileToken) => {
              await verifyEmail(token, password, confirmation, turnstileToken);
              setDone(true);
            }}
          />
        </>
      )}
    </AuthLayout>
  );
}
