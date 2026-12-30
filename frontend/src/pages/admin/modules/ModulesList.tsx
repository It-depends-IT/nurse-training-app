import { useDisclosure } from '@mantine/hooks';
import { useState } from 'react';
import { Link } from 'react-router';
import { casesApi, departmentsApi, modulesApi } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import EmptyState from '@/elements/feedback/EmptyState.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import SearchInput from '@/elements/input/SearchInput.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import { can } from '@/lib/auth/permissions.ts';
import { studyTime } from '@/lib/format/labels.ts';
import { ContentStatusBadge } from '@/pages/admin/ContentStatus.tsx';
import ModuleFormModal from '@/pages/admin/modules/ModuleFormModal.tsx';
import { matches, useCmsList } from '@/pages/admin/useCms.ts';
import { useCurrentUser } from '@/providers/AuthProvider.tsx';

export default function ModulesList() {
  const user = useCurrentUser();
  const [search, setSearch] = useState('');
  const [createOpened, createModal] = useDisclosure(false);

  const modules = useCmsList('modules', modulesApi);
  const departments = useCmsList('company-departments', departmentsApi, can(user, 'DEPARTMENTS'));
  const cases = useCmsList('cases', casesApi, can(user, 'CASES'));

  const departmentName = (id: string) => departments.data?.find((department) => department.uuid === id)?.name;

  return (
    <PageContainer title='Modules'>
      <PageHeader
        title='Modules'
        description='Een module hoort bij een afdeling en bevat casussen, theorie en een eindtoets.'
        actions={
          <>
            <SearchInput label='Zoek een module' placeholder='Zoek een module' value={search} onChange={setSearch} />
            {can(user, 'MODULES', 'WRITE') && <Button onClick={createModal.open}>Module toevoegen</Button>}
          </>
        }
      />

      <QueryBoundary queries={[modules]}>
        {() => {
          const visible = modules
            .data!.filter((module) => matches(search, module.title, module.description))
            .sort((a, b) => (a.title ?? '').localeCompare(b.title ?? ''));

          if (visible.length === 0) {
            return <EmptyState title={search ? 'Geen modules gevonden' : 'Nog geen modules'} />;
          }

          return (
            <div className='grid gap-4 sm:grid-cols-2 lg:grid-cols-3'>
              {visible.map((module) => {
                const caseCount = cases.data?.filter((item) => item.module_uuid === module.uuid).length;
                const time = studyTime(module.estimated_study_time);

                return (
                  <Card key={module.uuid} className='flex flex-col gap-2'>
                    <div className='flex flex-wrap items-center gap-3'>
                      <h2 className='text-lg font-semibold'>{module.title ?? 'Naamloze module'}</h2>
                      <ContentStatusBadge status={module.status} />
                    </div>
                    {departmentName(module.department_uuid) && (
                      <p className='text-sm text-ink-secondary'>Afdeling: {departmentName(module.department_uuid)}</p>
                    )}
                    <div className='flex flex-wrap gap-x-4 text-sm text-ink-secondary'>
                      {caseCount !== undefined && (
                        <span>
                          {caseCount} {caseCount === 1 ? 'casus' : 'casussen'}
                        </span>
                      )}
                      {time && <span>{time}</span>}
                      {module.certificate_enabled && <span>Met certificaat</span>}
                    </div>
                    <div className='mt-auto border-t border-ink pt-3'>
                      <Button component={Link} to={`/admin/modules/${module.uuid}`} fullWidth>
                        Open module
                      </Button>
                    </div>
                  </Card>
                );
              })}
            </div>
          );
        }}
      </QueryBoundary>

      <ModuleFormModal opened={createOpened} onClose={createModal.close} />
    </PageContainer>
  );
}
