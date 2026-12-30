import { Select, Table, TextInput } from '@mantine/core';
import { useInfiniteQuery } from '@tanstack/react-query';
import { useState } from 'react';
import type { AuditAction, AuditLog } from '@/lib/types/api.ts';
import { AUDIT_LOG_PAGE_SIZE, type AuditLogFilters, getAuditLogs } from '@/api/cms/auditLogs.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import Badge from '@/elements/data/Badge.tsx';
import EmptyState from '@/elements/feedback/EmptyState.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import { formatDateTime } from '@/lib/format/date.ts';
import { describeUserAgent } from '@/lib/format/userAgent.ts';
import { queryKeys } from '@/lib/queryKeys.ts';

const ACTIONS: Record<AuditAction, { label: string; tone: 'neutral' | 'success' | 'warning' | 'danger' }> = {
  CREATE: { label: 'Aangemaakt', tone: 'success' },
  UPDATE: { label: 'Gewijzigd', tone: 'warning' },
  DELETE: { label: 'Verwijderd', tone: 'danger' },
  LOGIN: { label: 'Ingelogd', tone: 'neutral' },
  LOGIN_FAILED: { label: 'Inloggen mislukt', tone: 'danger' },
  SESSION_REVOKED: { label: 'Sessie beëindigd', tone: 'neutral' },
  ACCESS_DENIED: { label: 'Toegang geweigerd', tone: 'danger' },
  PRUNE: { label: 'Opgeschoond', tone: 'neutral' },
};

/** Database tables, as the backend names them in `resource`. */
const RESOURCES: Record<string, string> = {
  assets: 'Afbeeldingen en bestanden',
  audit_logs: 'Logboek',
  cases: 'Casussen',
  companies: 'Organisaties',
  company_brandings: 'Huisstijl',
  company_departments: 'Afdelingen',
  course_reminder_settings: 'Instellingen voor herinneringen',
  course_reminders: 'Herinneringen',
  email_verifications: 'E-mailbevestigingen',
  module_certificates: 'Certificaten',
  modules: 'Modules',
  options: 'Antwoorden',
  passkeys: 'Passkeys',
  password_resets: 'Wachtwoordherstel',
  questions: 'Vragen',
  role_permissions: 'Rechten van rollen',
  roles: 'Rollen',
  terms: 'Begrippen',
  theory: 'Theorie',
  tokens: 'Sessies',
  user_case_progress: 'Voortgang',
  user_departments: 'Afdelingen van accounts',
  user_roles: 'Rollen van accounts',
  users: 'Accounts',
};

const ACTION_OPTIONS = Object.entries(ACTIONS).map(([value, { label }]) => ({ value, label }));
const RESOURCE_OPTIONS = Object.entries(RESOURCES)
  .map(([value, label]) => ({ value, label }))
  .sort((a, b) => a.label.localeCompare(b.label));

/** Midnight local time of a date input's value, `offset` days later. */
function startOfDay(date: string, offset = 0) {
  if (!date) return undefined;
  const [year, month, day] = date.split('-').map(Number);
  return new Date(year, month - 1, day + offset).toISOString();
}

export default function AuditLogs() {
  const [action, setAction] = useState<string | null>(null);
  const [resource, setResource] = useState<string | null>(null);
  const [from, setFrom] = useState('');
  const [to, setTo] = useState('');

  const filters: AuditLogFilters = {
    action: (action as AuditAction | null) ?? undefined,
    resource: resource ?? undefined,
    from: startOfDay(from),
    // `to` is exclusive, while people expect the chosen day to be included
    to: startOfDay(to, 1),
  };

  const logs = useInfiniteQuery({
    queryKey: [...queryKeys.cms.list('audit-logs'), filters],
    queryFn: ({ pageParam }) => getAuditLogs(filters, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (page) => (page.length === AUDIT_LOG_PAGE_SIZE ? page[page.length - 1].uuid : undefined),
  });

  return (
    <PageContainer title='Logboek'>
      <PageHeader title='Logboek' description='Wie wat heeft gewijzigd, en wie er heeft ingelogd. Nieuwste eerst.' />

      <div className='mb-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-4'>
        <Select
          label='Actie'
          placeholder='Alle acties'
          clearable
          data={ACTION_OPTIONS}
          value={action}
          onChange={setAction}
        />
        <Select
          label='Onderdeel'
          placeholder='Alle onderdelen'
          clearable
          searchable
          data={RESOURCE_OPTIONS}
          value={resource}
          onChange={setResource}
        />
        <TextInput
          label='Van'
          type='date'
          max={to || undefined}
          value={from}
          onChange={(event) => setFrom(event.currentTarget.value)}
        />
        <TextInput
          label='Tot en met'
          type='date'
          min={from || undefined}
          value={to}
          onChange={(event) => setTo(event.currentTarget.value)}
        />
      </div>

      <QueryBoundary queries={[logs]}>
        {() => {
          const entries = logs.data!.pages.flat();
          if (entries.length === 0) return <EmptyState title='Geen gebeurtenissen gevonden' />;

          return (
            <>
              <ul className='flex flex-col gap-3'>
                {entries.map((entry) => (
                  <li key={entry.uuid}>
                    <LogEntry entry={entry} />
                  </li>
                ))}
              </ul>
              {logs.hasNextPage && (
                <div className='mt-6 flex justify-center'>
                  <Button variant='secondary' loading={logs.isFetchingNextPage} onClick={() => logs.fetchNextPage()}>
                    Meer laden
                  </Button>
                </div>
              )}
            </>
          );
        }}
      </QueryBoundary>
    </PageContainer>
  );
}

function LogEntry({ entry }: { entry: AuditLog }) {
  const [opened, setOpened] = useState(false);
  const { label, tone } = ACTIONS[entry.action];

  return (
    <Card radius='m' padding='none' className='px-5 py-4'>
      <div className='flex flex-wrap items-center justify-between gap-3'>
        <div className='min-w-0'>
          <div className='flex flex-wrap items-center gap-3'>
            <Badge tone={tone}>{label}</Badge>
            {entry.resource && <span className='font-semibold'>{RESOURCES[entry.resource] ?? entry.resource}</span>}
          </div>
          <p className='mt-1 text-sm break-words text-ink-secondary'>
            {formatDateTime(entry.created_at)} ·{' '}
            {entry.actor_email ?? (entry.request_uuid ? 'Niet ingelogd' : 'Systeem')}
          </p>
        </div>
        <Button variant='subtle' size='sm' aria-expanded={opened} onClick={() => setOpened(!opened)}>
          {opened ? 'Verberg details' : 'Details'}
        </Button>
      </div>
      {opened && <LogDetails entry={entry} />}
    </Card>
  );
}

function LogDetails({ entry }: { entry: AuditLog }) {
  const facts = [
    ['Kenmerk', entry.resource_id],
    ['Handeling', entry.operation],
    ['Service', entry.service],
    ['IP-adres', entry.ip_address],
    ['Apparaat', entry.user_agent && describeUserAgent(entry.user_agent)],
  ].filter(([, value]) => value);
  const changes = Object.entries(entry.changes ?? {});

  return (
    <div className='mt-4 border-t border-line-subtle pt-4'>
      <dl className='mb-4 grid grid-cols-[auto_1fr] gap-x-6 gap-y-1 text-sm'>
        {facts.map(([name, value]) => (
          <div key={name} className='contents'>
            <dt className='font-semibold'>{name}</dt>
            <dd className='break-all'>{value}</dd>
          </div>
        ))}
      </dl>
      {changes.length > 0 && (
        <Table.ScrollContainer minWidth={480}>
          <Table layout='fixed'>
            <Table.Thead>
              <Table.Tr>
                <Table.Th>Veld</Table.Th>
                <Table.Th>Oud</Table.Th>
                <Table.Th>Nieuw</Table.Th>
              </Table.Tr>
            </Table.Thead>
            <Table.Tbody>
              {changes.map(([field, change]) => {
                const { old: before, new: after } = toChange(change);
                return (
                  <Table.Tr key={field}>
                    <Table.Td className='align-top break-words'>{field}</Table.Td>
                    <Table.Td className='align-top break-words'>{formatValue(before)}</Table.Td>
                    <Table.Td className='align-top break-words'>{formatValue(after)}</Table.Td>
                  </Table.Tr>
                );
              })}
            </Table.Tbody>
          </Table>
        </Table.ScrollContainer>
      )}
    </div>
  );
}

/** A changed column is `{old, new}`, with either left out when there is none. Details of an event are a plain value. */
function toChange(change: unknown): { old?: unknown; new?: unknown } {
  if (typeof change === 'object' && change !== null && ('old' in change || 'new' in change)) return change;
  return { new: change };
}

function formatValue(value: unknown) {
  if (value === null || value === undefined || value === '') return '–';
  if (typeof value === 'boolean') return value ? 'Ja' : 'Nee';
  return typeof value === 'object' ? JSON.stringify(value) : String(value);
}
