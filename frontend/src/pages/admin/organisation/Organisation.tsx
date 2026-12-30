import { Checkbox, Modal, SegmentedControl, Stack, Table, Textarea, TextInput } from '@mantine/core';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import type { Company, CompanyDepartment, PermissionAccess, PermissionResource, Role } from '@/lib/types/api.ts';
import { createRole, deleteRole, type RoleInput, updateRole, getRoles } from '@/api/auth/roles.ts';
import { companiesApi, departmentsApi } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import Badge from '@/elements/data/Badge.tsx';
import EmptyState from '@/elements/feedback/EmptyState.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import FilterChips from '@/elements/navigation/FilterChips.tsx';
import { can } from '@/lib/auth/permissions.ts';
import { confirm } from '@/lib/confirm.ts';
import { notify } from '@/lib/notify.ts';
import { queryKeys } from '@/lib/queryKeys.ts';
import Branding from '@/pages/admin/organisation/Branding.tsx';
import CourseReminders from '@/pages/admin/organisation/CourseReminders.tsx';
import { useCurrentUser } from '@/providers/AuthProvider.tsx';
import { useCmsList, useCmsMutations } from '@/pages/admin/useCms.ts';

type Tab = 'departments' | 'roles' | 'branding' | 'reminders' | 'companies';

export const RESOURCE_LABELS: Record<PermissionResource, string> = {
  USERS: 'Accounts',
  DEPARTMENTS: 'Afdelingen',
  USER_DEPARTMENTS: 'Afdelingen van accounts',
  MODULES: 'Modules',
  THEORIES: 'Theorie',
  CASES: 'Casussen',
  TERMS: 'Begrippen',
  QUESTIONS: 'Vragen',
  OPTIONS: 'Antwoorden',
  USER_CASE_PROGRESS: 'Voortgang',
  ROLES: 'Rollen',
  ASSETS: 'Afbeeldingen',
  COMPANY_BRANDING: 'Huisstijl',
  COURSE_REMINDERS: 'Herinneringen',
  AUDIT_LOGS: 'Logboek',
};

export default function Organisation() {
  const user = useCurrentUser();
  const tabs = [
    ...(can(user, 'DEPARTMENTS') ? [{ value: 'departments' as const, label: 'Afdelingen' }] : []),
    ...(can(user, 'ROLES') ? [{ value: 'roles' as const, label: 'Rollen' }] : []),
    ...(can(user, 'COMPANY_BRANDING') ? [{ value: 'branding' as const, label: 'Huisstijl' }] : []),
    ...(can(user, 'COURSE_REMINDERS') ? [{ value: 'reminders' as const, label: 'Herinneringen' }] : []),
    ...(user.general_admin ? [{ value: 'companies' as const, label: 'Organisaties' }] : []),
  ];
  const [tab, setTab] = useState<Tab>(tabs[0]?.value ?? 'departments');

  return (
    <PageContainer title='Organisatie'>
      <PageHeader title='Organisatie' description={user.company?.name ?? undefined} />
      {tabs.length === 0 ? (
        <EmptyState title='Je hebt geen toegang tot de organisatie-instellingen' />
      ) : (
        <>
          <div className='mb-6'>
            <FilterChips label='Onderdeel' options={tabs} value={tab} onChange={setTab} />
          </div>
          {tab === 'departments' && <Departments />}
          {tab === 'roles' && <Roles />}
          {tab === 'branding' && <Branding />}
          {tab === 'reminders' && <CourseReminders />}
          {tab === 'companies' && <Companies />}
        </>
      )}
    </PageContainer>
  );
}

function Departments() {
  const user = useCurrentUser();
  const departments = useCmsList('company-departments', departmentsApi);
  const { create, update, remove } = useCmsMutations(departmentsApi, {
    saved: 'Afdeling opgeslagen.',
    removed: 'Afdeling verwijderd.',
  });
  const [editing, setEditing] = useState<{ department?: CompanyDepartment } | null>(null);
  const canWrite = can(user, 'DEPARTMENTS', 'WRITE');

  return (
    <>
      {canWrite && (
        <div className='mb-4 flex justify-end'>
          <Button onClick={() => setEditing({})}>Afdeling toevoegen</Button>
        </div>
      )}
      <QueryBoundary queries={[departments]}>
        {() =>
          departments.data!.length === 0 ? (
            <EmptyState title='Nog geen afdelingen' />
          ) : (
            <div className='flex flex-col gap-3'>
              {[...departments.data!]
                .sort((a, b) => (a.name ?? '').localeCompare(b.name ?? ''))
                .map((department) => (
                  <Card key={department.uuid} radius='m' className='flex flex-wrap items-center justify-between gap-4'>
                    <div>
                      <h2 className='font-semibold'>{department.name ?? 'Naamloze afdeling'}</h2>
                      {department.description && <p className='text-sm text-ink-secondary'>{department.description}</p>}
                    </div>
                    {canWrite && (
                      <div className='flex gap-2'>
                        <Button variant='secondary' size='sm' onClick={() => setEditing({ department })}>
                          Bewerken
                        </Button>
                        <Button
                          variant='danger'
                          size='sm'
                          onClick={async () => {
                            const confirmed = await confirm({
                              title: 'Afdeling verwijderen',
                              message: `Weet je zeker dat je "${department.name}" verwijdert? Alle modules van de afdeling worden ook verwijderd.`,
                              confirmLabel: 'Verwijderen',
                              danger: true,
                            });
                            if (confirmed) remove.mutate(department.uuid);
                          }}
                        >
                          Verwijderen
                        </Button>
                      </div>
                    )}
                  </Card>
                ))}
            </div>
          )
        }
      </QueryBoundary>

      <NameDescriptionModal
        opened={editing !== null}
        title={editing?.department ? 'Afdeling bewerken' : 'Afdeling toevoegen'}
        initial={editing?.department}
        loading={create.isPending || update.isPending}
        onClose={() => setEditing(null)}
        onSubmit={async ({ name, description }) => {
          const body = { company_uuid: editing?.department?.company_uuid ?? user.company_uuid, name, description };
          if (editing?.department) await update.mutateAsync({ id: editing.department.uuid, body });
          else await create.mutateAsync(body);
          setEditing(null);
        }}
      />
    </>
  );
}

interface NameDescriptionModalProps {
  opened: boolean;
  title: string;
  initial?: { name: string | null; description: string | null };
  loading: boolean;
  onClose: () => void;
  onSubmit: (values: { name: string; description: string | null }) => Promise<void>;
}

function NameDescriptionModal({ opened, title, initial, loading, onClose, onSubmit }: NameDescriptionModalProps) {
  return (
    <Modal opened={opened} onClose={onClose} title={title}>
      {opened && <NameDescriptionForm initial={initial} loading={loading} onClose={onClose} onSubmit={onSubmit} />}
    </Modal>
  );
}

function NameDescriptionForm({ initial, loading, onClose, onSubmit }: Omit<NameDescriptionModalProps, 'opened' | 'title'>) {
  const [name, setName] = useState(initial?.name ?? '');
  const [description, setDescription] = useState(initial?.description ?? '');

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        onSubmit({ name: name.trim(), description: description.trim() || null });
      }}
    >
      <Stack gap='md'>
        <TextInput label='Naam' required maxLength={255} data-autofocus value={name} onChange={(event) => setName(event.currentTarget.value)} />
        <Textarea label='Beschrijving' autosize minRows={2} value={description} onChange={(event) => setDescription(event.currentTarget.value)} />
        <div className='flex justify-end gap-3'>
          <Button variant='secondary' onClick={onClose}>
            Annuleren
          </Button>
          <Button type='submit' loading={loading} disabled={!name.trim()}>
            Opslaan
          </Button>
        </div>
      </Stack>
    </form>
  );
}

function Roles() {
  const user = useCurrentUser();
  const queryClient = useQueryClient();
  const companyId = user.company_uuid;
  const roles = useQuery({ queryKey: queryKeys.roles(companyId), queryFn: () => getRoles(companyId) });
  const [editing, setEditing] = useState<{ role?: Role } | null>(null);
  const canWrite = can(user, 'ROLES', 'WRITE');

  const onSettled = () => queryClient.invalidateQueries({ queryKey: queryKeys.roles(companyId) });
  const save = useMutation({
    mutationFn: ({ id, body }: { id?: string; body: RoleInput }) =>
      id ? updateRole(companyId, id, body) : createRole(companyId, body),
    onSuccess: () => {
      notify.success('Rol opgeslagen.');
      setEditing(null);
    },
    onError: notify.apiError,
    onSettled,
  });
  const remove = useMutation({
    mutationFn: (id: string) => deleteRole(companyId, id),
    onSuccess: () => notify.success('Rol verwijderd.'),
    onError: notify.apiError,
    onSettled,
  });

  return (
    <>
      {canWrite && (
        <div className='mb-4 flex justify-end'>
          <Button onClick={() => setEditing({})}>Rol toevoegen</Button>
        </div>
      )}
      <QueryBoundary queries={[roles]}>
        {() => (
          <div className='flex flex-col gap-3'>
            {roles.data!.map((role) => {
              // The built-in admin roles can't be changed
              const editable = canWrite && role.type === 'CUSTOM';
              return (
                <Card key={role.uuid} radius='m' className='flex flex-wrap items-center justify-between gap-4'>
                  <div className='min-w-0'>
                    <div className='flex flex-wrap items-center gap-2'>
                      <h2 className='font-semibold'>{role.name}</h2>
                      {role.is_default && <Badge tone='neutral'>Standaard voor nieuwe accounts</Badge>}
                      {role.type !== 'CUSTOM' && <Badge tone='success'>Beheerder</Badge>}
                    </div>
                    {role.description && <p className='text-sm text-ink-secondary'>{role.description}</p>}
                    {role.type === 'CUSTOM' && (
                      <p className='text-sm text-ink-secondary'>
                        {(role.permissions ?? []).length === 0
                          ? 'Geen rechten'
                          : (role.permissions ?? [])
                              .map((permission) => `${RESOURCE_LABELS[permission.resource]} (${permission.access === 'WRITE' ? 'bewerken' : 'bekijken'})`)
                              .join(', ')}
                      </p>
                    )}
                  </div>
                  {editable && (
                    <div className='flex gap-2'>
                      <Button variant='secondary' size='sm' onClick={() => setEditing({ role })}>
                        Bewerken
                      </Button>
                      <Button
                        variant='danger'
                        size='sm'
                        onClick={async () => {
                          const confirmed = await confirm({
                            title: 'Rol verwijderen',
                            message: `Weet je zeker dat je de rol "${role.name}" verwijdert?`,
                            confirmLabel: 'Verwijderen',
                            danger: true,
                          });
                          if (confirmed) remove.mutate(role.uuid);
                        }}
                      >
                        Verwijderen
                      </Button>
                    </div>
                  )}
                </Card>
              );
            })}
          </div>
        )}
      </QueryBoundary>

      <Modal opened={editing !== null} onClose={() => setEditing(null)} title={editing?.role ? 'Rol bewerken' : 'Rol toevoegen'} size='lg'>
        {editing && (
          <RoleForm
            role={editing.role}
            loading={save.isPending}
            onClose={() => setEditing(null)}
            onSubmit={(body) => save.mutate({ id: editing.role?.uuid, body })}
          />
        )}
      </Modal>
    </>
  );
}

type AccessLevel = 'NONE' | PermissionAccess;

function RoleForm({ role, loading, onClose, onSubmit }: { role?: Role; loading: boolean; onClose: () => void; onSubmit: (body: RoleInput) => void }) {
  const [name, setName] = useState(role?.name ?? '');
  const [description, setDescription] = useState(role?.description ?? '');
  const [isDefault, setIsDefault] = useState(role?.is_default ?? false);
  const [access, setAccess] = useState<Record<PermissionResource, AccessLevel>>(() => {
    const initial = Object.fromEntries(Object.keys(RESOURCE_LABELS).map((resource) => [resource, 'NONE'])) as Record<
      PermissionResource,
      AccessLevel
    >;
    for (const permission of role?.permissions ?? []) initial[permission.resource] = permission.access;
    return initial;
  });

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        onSubmit({
          name: name.trim(),
          description: description.trim() || null,
          is_default: isDefault,
          permissions: (Object.entries(access) as [PermissionResource, AccessLevel][])
            .filter(([, level]) => level !== 'NONE')
            .map(([resource, level]) => ({ resource, access: level as PermissionAccess })),
        });
      }}
    >
      <Stack gap='md'>
        <TextInput label='Naam' required maxLength={255} value={name} onChange={(event) => setName(event.currentTarget.value)} />
        <Textarea label='Beschrijving' autosize minRows={2} value={description} onChange={(event) => setDescription(event.currentTarget.value)} />
        <Checkbox
          label='Standaardrol: nieuwe accounts krijgen deze rol automatisch'
          checked={isDefault}
          onChange={(event) => setIsDefault(event.currentTarget.checked)}
        />
        <Table>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>Onderdeel</Table.Th>
              <Table.Th>Rechten</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {(Object.keys(RESOURCE_LABELS) as PermissionResource[]).map((resource) => (
              <Table.Tr key={resource}>
                <Table.Td>{RESOURCE_LABELS[resource]}</Table.Td>
                <Table.Td>
                  <SegmentedControl
                    size='xs'
                    aria-label={`Rechten voor ${RESOURCE_LABELS[resource]}`}
                    data={[
                      { value: 'NONE', label: 'Geen' },
                      { value: 'READ', label: 'Bekijken' },
                      { value: 'WRITE', label: 'Bewerken' },
                    ]}
                    value={access[resource]}
                    onChange={(value) => setAccess({ ...access, [resource]: value as AccessLevel })}
                  />
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
        <div className='flex justify-end gap-3'>
          <Button variant='secondary' onClick={onClose}>
            Annuleren
          </Button>
          <Button type='submit' loading={loading} disabled={!name.trim()}>
            Opslaan
          </Button>
        </div>
      </Stack>
    </form>
  );
}

function Companies() {
  const companies = useCmsList('companies', companiesApi);
  const { create, update, remove } = useCmsMutations(companiesApi, {
    saved: 'Organisatie opgeslagen.',
    removed: 'Organisatie verwijderd.',
  });
  const [editing, setEditing] = useState<{ company?: Company } | null>(null);

  return (
    <>
      <div className='mb-4 flex justify-end'>
        <Button onClick={() => setEditing({})}>Organisatie toevoegen</Button>
      </div>
      <QueryBoundary queries={[companies]}>
        {() => (
          <div className='flex flex-col gap-3'>
            {companies.data!.map((company) => (
              <Card key={company.uuid} radius='m' className='flex flex-wrap items-center justify-between gap-4'>
                <div>
                  <h2 className='font-semibold'>{company.name ?? 'Naamloze organisatie'}</h2>
                  <p className='text-sm text-ink-secondary'>
                    {[company.domain, company.description].filter(Boolean).join(' · ')}
                  </p>
                </div>
                <div className='flex gap-2'>
                  <Button variant='secondary' size='sm' onClick={() => setEditing({ company })}>
                    Bewerken
                  </Button>
                  <Button
                    variant='danger'
                    size='sm'
                    onClick={async () => {
                      const confirmed = await confirm({
                        title: 'Organisatie verwijderen',
                        message: `Weet je zeker dat je "${company.name}" met alle accounts, afdelingen en modules verwijdert?`,
                        confirmLabel: 'Verwijderen',
                        danger: true,
                      });
                      if (confirmed) remove.mutate(company.uuid);
                    }}
                  >
                    Verwijderen
                  </Button>
                </div>
              </Card>
            ))}
          </div>
        )}
      </QueryBoundary>

      <Modal opened={editing !== null} onClose={() => setEditing(null)} title={editing?.company ? 'Organisatie bewerken' : 'Organisatie toevoegen'}>
        {editing && (
          <CompanyForm
            company={editing.company}
            loading={create.isPending || update.isPending}
            onClose={() => setEditing(null)}
            onSubmit={async (body) => {
              if (editing.company) await update.mutateAsync({ id: editing.company.uuid, body });
              else await create.mutateAsync(body);
              setEditing(null);
            }}
          />
        )}
      </Modal>
    </>
  );
}

function CompanyForm({
  company,
  loading,
  onClose,
  onSubmit,
}: {
  company?: Company;
  loading: boolean;
  onClose: () => void;
  onSubmit: (body: { name: string | null; description: string | null; domain: string | null }) => void;
}) {
  const [values, setValues] = useState({
    name: company?.name ?? '',
    description: company?.description ?? '',
    domain: company?.domain ?? '',
  });

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        onSubmit({
          name: values.name.trim() || null,
          description: values.description.trim() || null,
          domain: values.domain.trim() || null,
        });
      }}
    >
      <Stack gap='md'>
        <TextInput label='Naam' required value={values.name} onChange={(event) => setValues({ ...values, name: event.currentTarget.value })} />
        <TextInput
          label='E-maildomein'
          description='Wie zich registreert met een adres op dit domein, komt bij deze organisatie.'
          placeholder='umcg.nl'
          value={values.domain}
          onChange={(event) => setValues({ ...values, domain: event.currentTarget.value })}
        />
        <Textarea
          label='Beschrijving'
          autosize
          minRows={2}
          value={values.description}
          onChange={(event) => setValues({ ...values, description: event.currentTarget.value })}
        />
        <div className='flex justify-end gap-3'>
          <Button variant='secondary' onClick={onClose}>
            Annuleren
          </Button>
          <Button type='submit' loading={loading} disabled={!values.name.trim()}>
            Opslaan
          </Button>
        </div>
      </Stack>
    </form>
  );
}
