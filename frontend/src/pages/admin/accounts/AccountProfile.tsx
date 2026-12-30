import { Checkbox, Modal, Select, Stack, TextInput } from '@mantine/core';
import { useForm } from '@mantine/form';
import { useDisclosure } from '@mantine/hooks';
import { IconX } from '@tabler/icons-react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router';
import type { User, UserStatus } from '@/lib/types/api.ts';
import { addUserRole, getRoles, getUserRoles, removeUserRole } from '@/api/auth/roles.ts';
import {
  addUserDepartment,
  deleteUserCaseProgress,
  getUserCaseProgress,
  getUserDepartments,
  removeUserDepartment,
} from '@/api/cms/links.ts';
import { casesApi, departmentsApi, modulesApi, usersApi } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import Badge from '@/elements/data/Badge.tsx';
import { AccountStatus, ProgressStatus } from '@/elements/data/StatusLabel.tsx';
import EmptyState from '@/elements/feedback/EmptyState.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import FilterChips from '@/elements/navigation/FilterChips.tsx';
import { can } from '@/lib/auth/permissions.ts';
import { confirm } from '@/lib/confirm.ts';
import { formatDate } from '@/lib/format/date.ts';
import {
  CASE_STATUS_LABELS,
  CASE_TYPE_LABELS,
  fullName,
  progressGroup,
  type ProgressGroup,
  USER_STATUS_LABELS,
} from '@/lib/format/labels.ts';
import { notify } from '@/lib/notify.ts';
import { queryKeys } from '@/lib/queryKeys.ts';
import { STATUS_OPTIONS } from '@/pages/admin/accounts/AccountsList.tsx';
import { bySortIndex, useCmsItem, useCmsList, useCmsMutations } from '@/pages/admin/useCms.ts';
import { useCurrentUser } from '@/providers/AuthProvider.tsx';

type ProgressFilter = 'all' | ProgressGroup;

const PROGRESS_FILTERS = [
  { value: 'all' as const, label: 'Alle casussen' },
  { value: 'not_started' as const, label: 'Nog niet gestart' },
  { value: 'started' as const, label: 'Gestart' },
  { value: 'completed' as const, label: 'Afgerond' },
];

export default function AccountProfile() {
  const { userId } = useParams() as { userId: string };
  const currentUser = useCurrentUser();
  const navigate = useNavigate();
  const [editOpened, editModal] = useDisclosure(false);

  const account = useCmsItem('users', usersApi, userId);
  const departments = useCmsList('company-departments', departmentsApi, can(currentUser, 'DEPARTMENTS'));
  const userDepartments = useQuery({
    queryKey: queryKeys.cms.list('user-departments'),
    queryFn: getUserDepartments,
    enabled: can(currentUser, 'USER_DEPARTMENTS'),
  });
  const { remove } = useCmsMutations(usersApi, { removed: 'Account verwijderd.' });

  const linkedDepartmentIds = (userDepartments.data ?? [])
    .filter((link) => link.user_uuid === userId)
    .map((link) => link.department_uuid);
  const departmentNames = linkedDepartmentIds
    .map((id) => departments.data?.find((department) => department.uuid === id)?.name)
    .filter(Boolean);

  return (
    <PageContainer title={account.data ? fullName(account.data) : 'Account'}>
      <QueryBoundary queries={[account]}>
        {() => {
          const data = account.data!;

          return (
            <>
              <PageHeader
                title={fullName(data)}
                actions={
                  <>
                    <Button component={Link} to='/admin/accounts' variant='secondary'>
                      Ga terug
                    </Button>
                    {can(currentUser, 'USERS', 'WRITE') && (
                      <>
                        <Button variant='secondary' onClick={editModal.open}>
                          Gegevens bewerken
                        </Button>
                        {data.uuid !== currentUser.uuid && (
                          <Button
                            variant='danger'
                            loading={remove.isPending}
                            onClick={async () => {
                              const confirmed = await confirm({
                                title: 'Account verwijderen',
                                message: `Weet je zeker dat je het account van ${fullName(data)} met alle voortgang verwijdert?`,
                                confirmLabel: 'Verwijderen',
                                danger: true,
                              });
                              if (confirmed) {
                                await remove.mutateAsync(data.uuid);
                                navigate('/admin/accounts');
                              }
                            }}
                          >
                            Verwijderen
                          </Button>
                        )}
                      </>
                    )}
                  </>
                }
              />

              <dl className='mb-8 grid max-w-xl grid-cols-[auto_1fr] gap-x-6 gap-y-2'>
                <dt className='font-semibold'>Afdeling</dt>
                <dd>{departmentNames.length > 0 ? departmentNames.join(', ') : '–'}</dd>
                <dt className='font-semibold'>E-mail</dt>
                <dd className='break-all'>{data.email}</dd>
                <dt className='font-semibold'>Status</dt>
                <dd>
                  <AccountStatus active={data.status !== 'INACTIVE'} label={USER_STATUS_LABELS[data.status]} />
                </dd>
                <dt className='font-semibold'>Tweestapsverificatie</dt>
                <dd>{data.totp_enabled ? 'Aan' : 'Uit'}</dd>
                <dt className='font-semibold'>Aangemaakt</dt>
                <dd>{formatDate(data.created_at)}</dd>
              </dl>

              <div className='mb-10 grid gap-6 lg:grid-cols-2'>
                {can(currentUser, 'USER_DEPARTMENTS') && can(currentUser, 'DEPARTMENTS') && (
                  <DepartmentsCard userId={userId} linkedIds={linkedDepartmentIds} />
                )}
                {can(currentUser, 'ROLES') && <RolesCard account={data} />}
              </div>

              <ProgressSection userId={userId} departmentIds={linkedDepartmentIds} />

              <Modal opened={editOpened} onClose={editModal.close} title='Gegevens bewerken'>
                {editOpened && <EditAccountForm account={data} onClose={editModal.close} />}
              </Modal>
            </>
          );
        }}
      </QueryBoundary>
    </PageContainer>
  );
}

function EditAccountForm({ account, onClose }: { account: User; onClose: () => void }) {
  const { update } = useCmsMutations(usersApi, { saved: 'Gegevens opgeslagen.' });
  const form = useForm({
    mode: 'controlled',
    initialValues: {
      name_first: account.name_first ?? '',
      name_last: account.name_last ?? '',
      email: account.email,
      status: account.status,
    },
  });

  const submit = form.onSubmit(async (values) => {
    await update.mutateAsync({
      id: account.uuid,
      body: {
        company_uuid: account.company_uuid,
        email: values.email.trim(),
        name_first: values.name_first.trim() || null,
        name_last: values.name_last.trim() || null,
        status: values.status as UserStatus,
      },
    });
    onClose();
  });

  return (
    <form onSubmit={submit}>
      <Stack gap='md'>
        <div className='grid gap-3 sm:grid-cols-2'>
          <TextInput label='Voornaam' {...form.getInputProps('name_first')} />
          <TextInput label='Achternaam' {...form.getInputProps('name_last')} />
        </div>
        <TextInput label='E-mailadres' type='email' required {...form.getInputProps('email')} />
        <Select label='Status' allowDeselect={false} data={STATUS_OPTIONS} {...form.getInputProps('status')} />
        <div className='flex justify-end gap-3'>
          <Button variant='secondary' onClick={onClose}>
            Annuleren
          </Button>
          <Button type='submit' loading={update.isPending}>
            Opslaan
          </Button>
        </div>
      </Stack>
    </form>
  );
}

function DepartmentsCard({ userId, linkedIds }: { userId: string; linkedIds: string[] }) {
  const currentUser = useCurrentUser();
  const queryClient = useQueryClient();
  const departments = useCmsList('company-departments', departmentsApi);
  const [selected, setSelected] = useState<string | null>(null);
  const canWrite = can(currentUser, 'USER_DEPARTMENTS', 'WRITE');

  const onSettled = () => queryClient.invalidateQueries({ queryKey: queryKeys.cms.all });
  const add = useMutation({
    mutationFn: (departmentId: string) => addUserDepartment(userId, departmentId),
    onSuccess: () => setSelected(null),
    onError: notify.apiError,
    onSettled,
  });
  const remove = useMutation({
    mutationFn: (departmentId: string) => removeUserDepartment(userId, departmentId),
    onError: notify.apiError,
    onSettled,
  });

  const name = (id: string) =>
    departments.data?.find((department) => department.uuid === id)?.name ?? 'Onbekende afdeling';
  const available = (departments.data ?? []).filter((department) => !linkedIds.includes(department.uuid));

  return (
    <Card>
      <h2 className='mb-1 text-lg font-semibold'>Afdelingen</h2>
      <p className='mb-4 text-sm text-ink-secondary'>De gebruiker volgt de modules van deze afdelingen.</p>
      {linkedIds.length === 0 ? (
        <p className='mb-4 text-sm text-ink-secondary'>Nog niet gekoppeld aan een afdeling.</p>
      ) : (
        <ul className='mb-4 flex flex-wrap gap-2'>
          {linkedIds.map((id) => (
            <li
              key={id}
              className='flex items-center gap-1 rounded-full bg-line-subtle py-1 pr-1 pl-3 text-sm font-semibold'
            >
              {name(id)}
              {canWrite && (
                <button
                  type='button'
                  className='rounded-full p-1 hover:bg-line'
                  aria-label={`${name(id)} ontkoppelen`}
                  onClick={async () => {
                    const confirmed = await confirm({
                      title: 'Afdeling ontkoppelen',
                      message: `"${name(id)}" ontkoppelen? De gebruiker ziet de modules van deze afdeling dan niet meer.`,
                      confirmLabel: 'Ontkoppelen',
                      danger: true,
                    });
                    if (confirmed) remove.mutate(id);
                  }}
                >
                  <IconX size={14} aria-hidden />
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
      {canWrite && available.length > 0 && (
        <div className='flex flex-wrap items-end gap-3'>
          <Select
            label='Afdeling koppelen'
            placeholder='Kies een afdeling'
            className='min-w-[220px] flex-1'
            data={available.map((department) => ({ value: department.uuid, label: department.name ?? 'Naamloos' }))}
            value={selected}
            onChange={setSelected}
          />
          <Button disabled={!selected} loading={add.isPending} onClick={() => selected && add.mutate(selected)}>
            Koppelen
          </Button>
        </div>
      )}
    </Card>
  );
}

function RolesCard({ account }: { account: User }) {
  const currentUser = useCurrentUser();
  const queryClient = useQueryClient();
  const companyId = account.company_uuid;
  const roles = useQuery({ queryKey: queryKeys.roles(companyId), queryFn: () => getRoles(companyId) });
  const userRoles = useQuery({
    queryKey: queryKeys.userRoles(companyId, account.uuid),
    queryFn: () => getUserRoles(companyId, account.uuid),
  });
  const canWrite = can(currentUser, 'ROLES', 'WRITE');

  const toggle = useMutation({
    mutationFn: ({ roleId, enabled }: { roleId: string; enabled: boolean }) =>
      enabled ? addUserRole(companyId, account.uuid, roleId) : removeUserRole(companyId, account.uuid, roleId),
    onError: notify.apiError,
    onSettled: () => queryClient.invalidateQueries({ queryKey: queryKeys.userRoles(companyId, account.uuid) }),
  });

  return (
    <Card>
      <h2 className='mb-1 text-lg font-semibold'>Rollen</h2>
      <p className='mb-4 text-sm text-ink-secondary'>Rollen bepalen wat de gebruiker in de administratie mag.</p>
      <QueryBoundary queries={[roles, userRoles]}>
        {() => (
          <Stack gap='sm'>
            {roles.data!.map((role) => (
              <Checkbox
                key={role.uuid}
                label={role.name}
                description={role.description}
                disabled={!canWrite || toggle.isPending}
                checked={userRoles.data!.some((userRole) => userRole.uuid === role.uuid)}
                onChange={(event) => toggle.mutate({ roleId: role.uuid, enabled: event.currentTarget.checked })}
              />
            ))}
            {roles.data!.length === 0 && <p className='text-sm text-ink-secondary'>Er zijn nog geen rollen.</p>}
          </Stack>
        )}
      </QueryBoundary>
    </Card>
  );
}

function ProgressSection({ userId, departmentIds }: { userId: string; departmentIds: string[] }) {
  const currentUser = useCurrentUser();
  const queryClient = useQueryClient();
  const [filter, setFilter] = useState<ProgressFilter>('all');

  const progress = useQuery({
    queryKey: queryKeys.cms.list('user-case-progress'),
    queryFn: getUserCaseProgress,
    enabled: can(currentUser, 'USER_CASE_PROGRESS'),
  });
  const cases = useCmsList('cases', casesApi, can(currentUser, 'CASES'));
  const modules = useCmsList('modules', modulesApi, can(currentUser, 'MODULES'));

  const reset = useMutation({
    mutationFn: (caseId: string) => deleteUserCaseProgress(userId, caseId),
    onSuccess: () => notify.success('Voortgang gewist.'),
    onError: notify.apiError,
    onSettled: () => queryClient.invalidateQueries({ queryKey: queryKeys.cms.list('user-case-progress') }),
  });

  if (!can(currentUser, 'USER_CASE_PROGRESS') || !can(currentUser, 'CASES') || !can(currentUser, 'MODULES'))
    return null;

  return (
    <section aria-labelledby='progress-title'>
      <h2 id='progress-title' className='mb-4 text-2xl font-semibold'>
        Voortgang
      </h2>
      <div className='mb-6'>
        <FilterChips label='Voortgang' options={PROGRESS_FILTERS} value={filter} onChange={setFilter} />
      </div>
      <QueryBoundary queries={[progress, cases, modules]}>
        {() => {
          const userProgress = progress.data!.filter((item) => item.user_uuid === userId);
          // The cases the user follows: those of their departments' modules, and any they made progress on
          const moduleIds = new Set(
            modules
              .data!.filter((module) => departmentIds.includes(module.department_uuid))
              .map((module) => module.uuid),
          );
          const rows = cases
            .data!.filter(
              (item) => moduleIds.has(item.module_uuid) || userProgress.some((entry) => entry.case_uuid === item.uuid),
            )
            .map((item) => ({
              item,
              module: modules.data!.find((module) => module.uuid === item.module_uuid),
              progress: userProgress.find((entry) => entry.case_uuid === item.uuid),
            }))
            .sort((a, b) => (a.module?.title ?? '').localeCompare(b.module?.title ?? '') || bySortIndex(a.item, b.item))
            .filter((row) => filter === 'all' || progressGroup(row.progress?.status) === filter);

          if (rows.length === 0) return <EmptyState title='Geen casussen' />;

          return (
            <div className='grid gap-4 md:grid-cols-2'>
              {rows.map(({ item, module, progress: entry }) => {
                const group = progressGroup(entry?.status);
                return (
                  <Card
                    key={item.uuid}
                    radius='m'
                    tone={group === 'completed' ? 'success' : group === 'started' ? 'warning' : 'neutral'}
                    className='flex flex-col gap-2'
                  >
                    <div className='flex flex-wrap items-center justify-between gap-2'>
                      <h3 className='font-semibold'>{item.name ?? 'Naamloze casus'}</h3>
                      {item.type === 'TEST' && <Badge>{CASE_TYPE_LABELS.TEST}</Badge>}
                    </div>
                    {module && <p className='text-sm text-ink-secondary'>{module.title}</p>}
                    <ProgressStatus group={group} label={entry ? CASE_STATUS_LABELS[entry.status] : undefined} />
                    <div className='flex flex-wrap gap-x-4 text-sm text-ink-secondary'>
                      {entry?.started_at && <span>Gestart {formatDate(entry.started_at)}</span>}
                      {entry?.completed_at && <span>Afgerond {formatDate(entry.completed_at)}</span>}
                      {entry?.deadline && <span>Deadline {formatDate(entry.deadline)}</span>}
                    </div>
                    {entry && can(currentUser, 'USER_CASE_PROGRESS', 'WRITE') && (
                      <div className='mt-1'>
                        <Button
                          variant='subtle'
                          size='sm'
                          loading={reset.isPending && reset.variables === item.uuid}
                          onClick={async () => {
                            const confirmed = await confirm({
                              title: 'Voortgang wissen',
                              message: `De voortgang van "${item.name}" wissen? De gebruiker begint de casus dan opnieuw.`,
                              confirmLabel: 'Wissen',
                              danger: true,
                            });
                            if (confirmed) reset.mutate(item.uuid);
                          }}
                        >
                          Voortgang wissen
                        </Button>
                      </div>
                    )}
                  </Card>
                );
              })}
            </div>
          );
        }}
      </QueryBoundary>
    </section>
  );
}
