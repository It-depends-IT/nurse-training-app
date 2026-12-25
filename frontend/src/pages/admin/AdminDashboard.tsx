import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router';
import { getUserCaseProgress } from '@/api/cms/links.ts';
import { casesApi, modulesApi, usersApi } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import { can } from '@/lib/auth/permissions.ts';
import { queryKeys } from '@/lib/queryKeys.ts';
import { useCurrentUser } from '@/providers/AuthProvider.tsx';
import { useCmsList } from '@/pages/admin/useCms.ts';

interface StatProps {
  label: string;
  value: number | undefined;
  to?: string;
  hint?: string;
}

function Stat({ label, value, to, hint }: StatProps) {
  return (
    <Card className='flex flex-col gap-1'>
      <p className='text-sm text-ink-secondary'>{label}</p>
      <p className='text-[2rem] leading-10 font-bold'>{value ?? '–'}</p>
      {hint && <p className='text-sm text-ink-secondary'>{hint}</p>}
      {to && (
        <Link to={to} className='mt-1 text-sm font-semibold text-brand underline'>
          Bekijken
        </Link>
      )}
    </Card>
  );
}

export default function AdminDashboard() {
  const user = useCurrentUser();
  const modules = useCmsList('modules', modulesApi, can(user, 'MODULES'));
  const cases = useCmsList('cases', casesApi, can(user, 'CASES'));
  const users = useCmsList('users', usersApi, can(user, 'USERS'));
  const progress = useQuery({
    queryKey: queryKeys.cms.list('user-case-progress'),
    queryFn: getUserCaseProgress,
    enabled: can(user, 'USER_CASE_PROGRESS'),
  });

  const caseCount = cases.data?.filter((item) => item.type === 'CASE').length;
  const testCount = cases.data?.filter((item) => item.type === 'TEST').length;
  const incomplete = cases.data?.filter((item) => !item.start_question_uuid).length;
  const onboarding = users.data?.filter((account) => account.status.startsWith('ONBOARDING')).length;
  const active = progress.data?.filter((entry) => entry.status === 'DOING' || entry.status === 'EXTENDED').length;
  const completed = progress.data?.filter((entry) => entry.status === 'COMPLETED').length;

  return (
    <PageContainer title='Dashboard'>
      <PageHeader
        title={`Welkom${user.name_first ? ` ${user.name_first}` : ''}`}
        description='Beheer de modules, casussen en accounts van je organisatie.'
        actions={
          can(user, 'MODULES') && (
            <Button component={Link} to='/admin/modules'>
              Naar modules
            </Button>
          )
        }
      />

      <div className='grid gap-4 sm:grid-cols-2 lg:grid-cols-3'>
        {can(user, 'MODULES') && <Stat label='Modules' value={modules.data?.length} to='/admin/modules' />}
        {can(user, 'CASES') && (
          <Stat
            label='Casussen'
            value={caseCount}
            hint={testCount !== undefined ? `En ${testCount} eindtoetsen` : undefined}
          />
        )}
        {can(user, 'CASES') && !!incomplete && (
          <Stat label='Casussen zonder startvraag' value={incomplete} hint='Deelnemers kunnen deze nog niet starten.' />
        )}
        {can(user, 'USERS') && (
          <Stat label='Accounts' value={users.data?.length} hint={onboarding !== undefined ? `${onboarding} aan het inwerken` : undefined} to='/admin/accounts' />
        )}
        {can(user, 'USER_CASE_PROGRESS') && <Stat label='Casussen bezig' value={active} />}
        {can(user, 'USER_CASE_PROGRESS') && <Stat label='Casussen afgerond' value={completed} />}
      </div>
    </PageContainer>
  );
}
