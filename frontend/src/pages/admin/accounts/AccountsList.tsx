import { Modal, Select, Stack, TextInput } from '@mantine/core';
import { useForm } from '@mantine/form';
import { useDisclosure } from '@mantine/hooks';
import { useState } from 'react';
import { Link, useNavigate } from 'react-router';
import type { UserStatus } from '@/lib/types/api.ts';
import { usersApi } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import { AccountStatus } from '@/elements/data/StatusLabel.tsx';
import EmptyState from '@/elements/feedback/EmptyState.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import SearchInput from '@/elements/input/SearchInput.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import FilterChips from '@/elements/navigation/FilterChips.tsx';
import { can } from '@/lib/auth/permissions.ts';
import { fullName, USER_STATUS_LABELS } from '@/lib/format/labels.ts';
import { useCurrentUser } from '@/providers/AuthProvider.tsx';
import { matches, useCmsList, useCmsMutations } from '@/pages/admin/useCms.ts';

type Filter = 'all' | 'active' | 'inactive';

const FILTERS = [
  { value: 'all' as const, label: 'Alle' },
  { value: 'active' as const, label: 'Actief' },
  { value: 'inactive' as const, label: 'Inactief' },
];

export const STATUS_OPTIONS = (Object.keys(USER_STATUS_LABELS) as UserStatus[]).map((status) => ({
  value: status,
  label: USER_STATUS_LABELS[status],
}));

export default function AccountsList() {
  const user = useCurrentUser();
  const [search, setSearch] = useState('');
  const [filter, setFilter] = useState<Filter>('all');
  const [createOpened, createModal] = useDisclosure(false);
  const users = useCmsList('users', usersApi);

  return (
    <PageContainer title='Accounts'>
      <PageHeader
        title='Accounts'
        actions={
          <>
            <SearchInput label='Zoek een account' placeholder='Zoek op naam of e-mail' value={search} onChange={setSearch} />
            {can(user, 'USERS', 'WRITE') && <Button onClick={createModal.open}>Account toevoegen</Button>}
          </>
        }
      />

      <div className='mb-6'>
        <FilterChips label='Status' options={FILTERS} value={filter} onChange={setFilter} />
      </div>

      <QueryBoundary queries={[users]}>
        {() => {
          const visible = users
            .data!.filter((account) => matches(search, account.name_first, account.name_last, account.email, fullName(account)))
            .filter((account) => filter === 'all' || (filter === 'inactive') === (account.status === 'INACTIVE'))
            .sort((a, b) => fullName(a).localeCompare(fullName(b)));

          if (visible.length === 0) return <EmptyState title='Geen accounts gevonden' />;

          return (
            <div className='grid gap-4 sm:grid-cols-2 lg:grid-cols-3'>
              {visible.map((account) => (
                <Card key={account.uuid} className='flex flex-col gap-2'>
                  <h2 className='truncate text-lg font-semibold'>{fullName(account)}</h2>
                  <p className='truncate text-sm text-ink-secondary'>{account.email}</p>
                  <AccountStatus active={account.status !== 'INACTIVE'} label={USER_STATUS_LABELS[account.status]} />
                  <div className='mt-auto border-t border-ink pt-3'>
                    <Button component={Link} to={`/admin/accounts/${account.uuid}`} fullWidth>
                      Ga naar profiel
                    </Button>
                  </div>
                </Card>
              ))}
            </div>
          );
        }}
      </QueryBoundary>

      <Modal opened={createOpened} onClose={createModal.close} title='Account toevoegen'>
        {createOpened && <CreateAccountForm onClose={createModal.close} />}
      </Modal>
    </PageContainer>
  );
}

function CreateAccountForm({ onClose }: { onClose: () => void }) {
  const user = useCurrentUser();
  const navigate = useNavigate();
  const { create } = useCmsMutations(usersApi, { saved: 'Account aangemaakt.' });

  const form = useForm({
    mode: 'controlled',
    initialValues: { name_first: '', name_last: '', email: '', status: 'ONBOARDING' as UserStatus },
    validate: { email: (value) => (/^\S+@\S+\.\S+$/.test(value.trim()) ? null : 'Vul een geldig e-mailadres in.') },
  });

  const submit = form.onSubmit(async (values) => {
    const created = await create.mutateAsync({
      company_uuid: user.company_uuid,
      email: values.email.trim(),
      name_first: values.name_first.trim() || null,
      name_last: values.name_last.trim() || null,
      status: values.status,
    });
    onClose();
    navigate(`/admin/accounts/${created.uuid}`);
  });

  return (
    <form onSubmit={submit}>
      <Stack gap='md'>
        <div className='grid gap-3 sm:grid-cols-2'>
          <TextInput label='Voornaam' data-autofocus {...form.getInputProps('name_first')} />
          <TextInput label='Achternaam' {...form.getInputProps('name_last')} />
        </div>
        <TextInput label='E-mailadres' type='email' required {...form.getInputProps('email')} />
        <Select label='Status' allowDeselect={false} data={STATUS_OPTIONS} {...form.getInputProps('status')} />
        <p className='text-sm text-ink-secondary'>
          Het account krijgt nog geen wachtwoord. De gebruiker stelt er een in via “Wachtwoord vergeten” op de
          inlogpagina.
        </p>
        <div className='flex justify-end gap-3'>
          <Button variant='secondary' onClick={onClose}>
            Annuleren
          </Button>
          <Button type='submit' loading={create.isPending}>
            Aanmaken
          </Button>
        </div>
      </Stack>
    </form>
  );
}
