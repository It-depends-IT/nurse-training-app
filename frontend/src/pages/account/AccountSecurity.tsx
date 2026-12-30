import { Alert, Modal, PasswordInput, PinInput, Stack, TextInput } from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import QRCode from 'qrcode';
import { useEffect, useState } from 'react';
import type { TotpSetup } from '@/lib/types/api.ts';
import { disableTwoFactor, enableTwoFactor, setupTwoFactor } from '@/api/auth/auth.ts';
import { deletePasskey, getPasskeys, passkeysSupported, registerPasskey } from '@/api/auth/passkeys.ts';
import { deleteSession, getSessions } from '@/api/auth/sessions.ts';
import { httpErrorToHuman } from '@/api/axios.ts';
import Button from '@/elements/buttons/Button.tsx';
import { useTurnstile } from '@/elements/captcha/Turnstile.tsx';
import Card from '@/elements/cards/Card.tsx';
import Badge from '@/elements/data/Badge.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import { confirm } from '@/lib/confirm.ts';
import { formatDateTime } from '@/lib/format/date.ts';
import { fullName, USER_STATUS_LABELS } from '@/lib/format/labels.ts';
import { describeUserAgent } from '@/lib/format/userAgent.ts';
import { notify } from '@/lib/notify.ts';
import { queryKeys } from '@/lib/queryKeys.ts';
import { useAuth, useCurrentUser } from '@/providers/AuthProvider.tsx';

export default function AccountSecurity() {
  const user = useCurrentUser();

  return (
    <PageContainer title='Mijn account'>
      <PageHeader title={fullName(user)} />
      <div className='mb-8 flex flex-col gap-1 text-sm'>
        <p>E-mail: {user.email}</p>
        {user.company?.name && <p>Organisatie: {user.company.name}</p>}
        <p>Status: {USER_STATUS_LABELS[user.status]}</p>
      </div>

      <div className='flex max-w-3xl flex-col gap-6'>
        <TwoFactorCard />
        <PasskeysCard />
        <SessionsCard />
      </div>
    </PageContainer>
  );
}

function TwoFactorCard() {
  const user = useCurrentUser();
  const { refreshUser } = useAuth();
  const [setup, setSetup] = useState<TotpSetup | null>(null);
  const [qrCode, setQrCode] = useState<string | null>(null);
  const [code, setCode] = useState('');
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (setup) QRCode.toDataURL(setup.url, { margin: 1, width: 200 }).then(setQrCode);
  }, [setup]);

  const start = useMutation({ mutationFn: setupTwoFactor, onSuccess: setSetup, onError: notify.apiError });

  const confirmCode = useMutation({
    mutationFn: () => (user.totp_enabled ? disableTwoFactor(code) : enableTwoFactor(code)),
    onSuccess: async () => {
      notify.success(user.totp_enabled ? 'Tweestapsverificatie is uitgeschakeld.' : 'Tweestapsverificatie staat aan.');
      setSetup(null);
      setCode('');
      setError(null);
      await refreshUser();
    },
    onError: (err) => setError(httpErrorToHuman(err)),
  });

  const [disableOpened, disable] = useDisclosure(false);

  return (
    <Card>
      <div className='mb-3 flex flex-wrap items-center justify-between gap-3'>
        <h2 className='text-lg font-semibold'>Tweestapsverificatie</h2>
        <Badge tone={user.totp_enabled ? 'success' : 'neutral'}>{user.totp_enabled ? 'Aan' : 'Uit'}</Badge>
      </div>
      <p className='mb-4 text-sm text-ink-secondary'>
        Na je wachtwoord vul je een code uit een authenticator-app in. Nodig om een passkey toe te voegen.
      </p>

      {user.totp_enabled ? (
        <Button variant='danger' onClick={disable.open}>
          Uitschakelen
        </Button>
      ) : setup ? (
        <Stack gap='md'>
          <p className='text-sm'>Scan de QR-code met je authenticator-app, of voer de sleutel handmatig in.</p>
          {qrCode && <img src={qrCode} alt='QR-code voor je authenticator-app' width={200} height={200} />}
          <code className='self-start rounded bg-line-subtle px-2 py-1 text-sm break-all'>{setup.secret}</code>
          <CodeInput value={code} onChange={setCode} error={error} />
          <div className='flex gap-3'>
            <Button variant='secondary' onClick={() => setSetup(null)}>
              Annuleren
            </Button>
            <Button disabled={code.length !== 6} loading={confirmCode.isPending} onClick={() => confirmCode.mutate()}>
              Inschakelen
            </Button>
          </div>
        </Stack>
      ) : (
        <Button onClick={() => start.mutate()} loading={start.isPending}>
          Instellen
        </Button>
      )}

      <Modal opened={disableOpened} onClose={disable.close} title='Tweestapsverificatie uitschakelen'>
        <Stack gap='md'>
          <p className='text-sm'>Vul een code uit je authenticator-app in om tweestapsverificatie uit te schakelen.</p>
          <CodeInput value={code} onChange={setCode} error={error} />
          <Button
            variant='danger'
            disabled={code.length !== 6}
            loading={confirmCode.isPending}
            onClick={() => confirmCode.mutate(undefined, { onSuccess: disable.close })}
          >
            Uitschakelen
          </Button>
        </Stack>
      </Modal>
    </Card>
  );
}

function CodeInput({
  value,
  onChange,
  error,
}: {
  value: string;
  onChange: (code: string) => void;
  error: string | null;
}) {
  return (
    <div>
      <p className='mb-2 text-sm font-semibold' id='totp-code-label'>
        Verificatiecode
      </p>
      <PinInput
        length={6}
        type='number'
        oneTimeCode
        value={value}
        onChange={onChange}
        aria-labelledby='totp-code-label'
      />
      {error && <p className='mt-2 text-sm text-danger'>{error}</p>}
    </div>
  );
}

function PasskeysCard() {
  const user = useCurrentUser();
  const queryClient = useQueryClient();
  const turnstile = useTurnstile();
  const passkeys = useQuery({
    queryKey: queryKeys.passkeys,
    queryFn: async () => getPasskeys(await turnstile.getToken()),
    // Every request costs a Turnstile check, and the list only changes from this page
    staleTime: Infinity,
  });
  const [addOpened, add] = useDisclosure(false);
  const [values, setValues] = useState({ name: '', password: '', code: '' });
  const [error, setError] = useState<string | null>(null);

  const register = useMutation({
    mutationFn: () => registerPasskey(values.name.trim(), values.password, values.code, turnstile.getToken),
    onSuccess: () => {
      notify.success('Passkey toegevoegd.');
      queryClient.invalidateQueries({ queryKey: queryKeys.passkeys });
      setValues({ name: '', password: '', code: '' });
      setError(null);
      add.close();
    },
    onError: (err) => setError(httpErrorToHuman(err)),
  });

  const remove = useMutation({
    mutationFn: async (id: string) => deletePasskey(id, await turnstile.getToken()),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.passkeys }),
    onError: notify.apiError,
  });

  return (
    <Card>
      <div className='mb-3 flex flex-wrap items-center justify-between gap-3'>
        <h2 className='text-lg font-semibold'>Passkeys</h2>
        {passkeysSupported() && (
          <Button variant='secondary' size='sm' onClick={add.open} disabled={!user.totp_enabled}>
            Passkey toevoegen
          </Button>
        )}
      </div>
      <p className='mb-4 text-sm text-ink-secondary'>
        Log in met je vingerafdruk, gezicht of beveiligingssleutel in plaats van je wachtwoord.
        {!user.totp_enabled && ' Zet eerst tweestapsverificatie aan.'}
      </p>
      {turnstile.widget}

      <QueryBoundary queries={[passkeys]}>
        {() =>
          passkeys.data!.length === 0 ? (
            <p className='text-sm text-ink-secondary'>Je hebt nog geen passkeys.</p>
          ) : (
            <ul className='flex flex-col divide-y divide-line-subtle'>
              {passkeys.data!.map((passkey) => (
                <li key={passkey.uuid} className='flex flex-wrap items-center justify-between gap-3 py-3'>
                  <div>
                    <p className='font-semibold'>{passkey.name}</p>
                    <p className='text-sm text-ink-secondary'>
                      Toegevoegd op {formatDateTime(passkey.created_at)}
                      {passkey.last_used && ` · laatst gebruikt op ${formatDateTime(passkey.last_used)}`}
                    </p>
                  </div>
                  <Button
                    variant='danger'
                    size='sm'
                    loading={remove.isPending && remove.variables === passkey.uuid}
                    onClick={async () => {
                      const confirmed = await confirm({
                        title: 'Passkey verwijderen',
                        message: `Weet je zeker dat je "${passkey.name}" wilt verwijderen?`,
                        confirmLabel: 'Verwijderen',
                        danger: true,
                      });
                      if (confirmed) remove.mutate(passkey.uuid);
                    }}
                  >
                    Verwijderen
                  </Button>
                </li>
              ))}
            </ul>
          )
        }
      </QueryBoundary>

      <Modal opened={addOpened} onClose={add.close} title='Passkey toevoegen'>
        <form
          onSubmit={(event) => {
            event.preventDefault();
            register.mutate();
          }}
        >
          <Stack gap='md'>
            {error && (
              <Alert color='red' role='alert'>
                {error}
              </Alert>
            )}
            <TextInput
              label='Naam'
              description='Bijvoorbeeld "Laptop" of "Telefoon".'
              required
              maxLength={255}
              value={values.name}
              onChange={(event) => setValues({ ...values, name: event.currentTarget.value })}
            />
            <PasswordInput
              label='Huidig wachtwoord'
              required
              autoComplete='current-password'
              value={values.password}
              onChange={(event) => setValues({ ...values, password: event.currentTarget.value })}
            />
            <CodeInput value={values.code} onChange={(code) => setValues({ ...values, code })} error={null} />
            <Button
              type='submit'
              loading={register.isPending}
              disabled={!values.name.trim() || !values.password || values.code.length !== 6}
            >
              Toevoegen
            </Button>
          </Stack>
        </form>
      </Modal>
    </Card>
  );
}

function SessionsCard() {
  const queryClient = useQueryClient();
  const { logout } = useAuth();
  const sessions = useQuery({ queryKey: queryKeys.sessions, queryFn: getSessions });

  const end = useMutation({
    mutationFn: deleteSession,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.sessions }),
    onError: notify.apiError,
  });

  return (
    <Card>
      <h2 className='mb-3 text-lg font-semibold'>Actieve sessies</h2>
      <p className='mb-4 text-sm text-ink-secondary'>
        Apparaten waarop je bent ingelogd. Beëindig sessies die je niet herkent.
      </p>
      <QueryBoundary queries={[sessions]}>
        {() => (
          <ul className='flex flex-col divide-y divide-line-subtle'>
            {sessions.data!.map((session) => (
              <li key={session.uuid} className='flex flex-wrap items-center justify-between gap-3 py-3'>
                <div className='min-w-0'>
                  <p className='flex flex-wrap items-center gap-2 font-semibold'>
                    <span className='break-all' title={session.user_agent ?? undefined}>
                      {describeUserAgent(session.user_agent)}
                    </span>
                    {session.current && <Badge tone='success'>Dit apparaat</Badge>}
                  </p>
                  <p className='text-sm text-ink-secondary'>
                    {session.login_method === 'PASSKEY' ? 'Passkey' : 'Wachtwoord'}
                    {session.ip_address && ` · ${session.ip_address}`} · ingelogd op{' '}
                    {formatDateTime(session.created_at)}
                  </p>
                </div>
                <Button
                  variant='danger'
                  size='sm'
                  loading={end.isPending && end.variables === session.uuid}
                  onClick={() => (session.current ? logout() : end.mutate(session.uuid))}
                >
                  {session.current ? 'Uitloggen' : 'Beëindigen'}
                </Button>
              </li>
            ))}
          </ul>
        )}
      </QueryBoundary>
    </Card>
  );
}
