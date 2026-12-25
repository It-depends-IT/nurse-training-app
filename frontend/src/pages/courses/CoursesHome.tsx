import { useQueries, useQuery } from '@tanstack/react-query';
import { Link } from 'react-router';
import { getCases, getModules } from '@/api/courses/courses.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import EmptyState from '@/elements/feedback/EmptyState.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import { isInProgress, progressGroup, studyTime } from '@/lib/format/labels.ts';
import { queryKeys } from '@/lib/queryKeys.ts';
import { toPlainText } from '@/lib/richText.ts';
import { useCurrentUser } from '@/providers/AuthProvider.tsx';

export default function CoursesHome() {
  const user = useCurrentUser();
  const modules = useQuery({ queryKey: queryKeys.courses.modules, queryFn: getModules });

  const casesPerModule = useQueries({
    queries: (modules.data ?? []).map((module) => ({
      queryKey: queryKeys.courses.cases(module.uuid),
      queryFn: () => getCases(module.uuid),
    })),
  });

  // The case the user is busy with, to continue where they left off
  const inProgress = casesPerModule
    .flatMap((query) => query.data ?? [])
    .find((item) => isInProgress(item.progress));

  return (
    <PageContainer title='Overzicht'>
      <PageHeader
        title={`Welkom${user.name_first ? ` ${user.name_first}` : ''}`}
        description='Kies een module om te oefenen of ga verder waar je gebleven was.'
      />

      {inProgress && (
        <Card className='mb-8 flex flex-wrap items-center justify-between gap-4 bg-line-subtle'>
          <div>
            <h2 className='text-lg font-semibold'>Ga verder: {inProgress.name}</h2>
            <p className='text-sm text-ink-secondary'>Je voortgang is bewaard bij je laatste keuze.</p>
          </div>
          <Button component={Link} to={`/modules/${inProgress.module_uuid}/cases/${inProgress.uuid}/play`}>
            Hervatten
          </Button>
        </Card>
      )}

      <QueryBoundary queries={[modules]}>
        {() =>
          modules.data!.length === 0 ? (
            <EmptyState title='Nog geen modules'>
              Je bent nog niet aan een afdeling met modules gekoppeld. Neem contact op met je leidinggevende.
            </EmptyState>
          ) : (
            <div className='grid gap-4 sm:grid-cols-2 lg:grid-cols-3'>
              {modules.data!.map((module, index) => {
                const cases = casesPerModule[index]?.data;
                const completed = cases?.filter((item) => progressGroup(item.progress.status) === 'completed').length;
                const time = studyTime(module.estimated_study_time);

                return (
                  <Card key={module.uuid} className='flex flex-col gap-3'>
                    <h2 className='text-lg font-semibold'>{module.title ?? 'Naamloze module'}</h2>
                    {module.description && (
                      <p className='line-clamp-3 text-sm text-ink-secondary'>{toPlainText(module.description)}</p>
                    )}
                    <div className='mt-auto flex flex-wrap gap-x-4 text-sm text-ink-secondary'>
                      {time && <span>Geschatte tijd: {time}</span>}
                      {cases && (
                        <span>
                          {completed} van {cases.length} afgerond
                        </span>
                      )}
                    </div>
                    <div className='border-t border-ink pt-3'>
                      <Button component={Link} to={`/modules/${module.uuid}`} fullWidth>
                        Ga naar module
                      </Button>
                    </div>
                  </Card>
                );
              })}
            </div>
          )
        }
      </QueryBoundary>
    </PageContainer>
  );
}
