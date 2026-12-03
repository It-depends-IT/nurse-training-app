import { useQuery } from '@tanstack/react-query';
import { Link, useParams, useSearchParams } from 'react-router';
import { getCases, getModule, getTheories } from '@/api/courses/courses.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import EmptyState from '@/elements/feedback/EmptyState.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import FilterChips from '@/elements/navigation/FilterChips.tsx';
import { progressGroup, studyTime } from '@/lib/format/labels.ts';
import { queryKeys } from '@/lib/queryKeys.ts';
import { toPlainText } from '@/lib/richText.ts';
import CaseProgressCard from '@/pages/courses/components/CaseProgressCard.tsx';
import { useHeaderTitle } from '@/stores/headerTitle.ts';

type Tab = 'cases' | 'theory' | 'tests';

const TABS = [
  { value: 'cases' as const, label: 'Casussen' },
  { value: 'theory' as const, label: 'Theorie' },
  { value: 'tests' as const, label: 'Eindtoets' },
];

const TITLES: Record<Tab, string> = { cases: 'Casussen', theory: 'Theorie', tests: 'Eindtoets' };

const DESCRIPTIONS: Record<Tab, string> = {
  cases: 'Kies een casus om te oefenen of ga verder waar je gebleven was. Je kunt een casus altijd opnieuw proberen.',
  theory: 'Lees de achtergrond bij de casussen. Je kunt de theorie ook tijdens een casus openen.',
  tests: 'Toets wat je in de casussen van deze module hebt geoefend.',
};

export default function ModulePage() {
  const { moduleId } = useParams() as { moduleId: string };
  const [params, setParams] = useSearchParams();
  const tab = (TABS.find((option) => option.value === params.get('tab'))?.value ?? 'cases') as Tab;

  const module = useQuery({ queryKey: queryKeys.courses.module(moduleId), queryFn: () => getModule(moduleId) });
  const cases = useQuery({ queryKey: queryKeys.courses.cases(moduleId), queryFn: () => getCases(moduleId) });
  const theories = useQuery({
    queryKey: queryKeys.courses.theories(moduleId),
    queryFn: () => getTheories(moduleId),
    enabled: tab === 'theory',
  });

  useHeaderTitle(module.data?.title ? `Module - ${module.data.title}` : null);

  const visibleCases = (cases.data ?? []).filter((item) =>
    tab === 'tests' ? item.type === 'TEST' : item.type === 'CASE',
  );
  const completed = visibleCases.filter((item) => progressGroup(item.progress.status) === 'completed').length;

  return (
    <PageContainer title={module.data?.title ?? 'Module'}>
      <PageHeader
        title={TITLES[tab]}
        description={DESCRIPTIONS[tab]}
        actions={
          <Button component={Link} to='/' variant='secondary'>
            Alle modules
          </Button>
        }
      />

      <div className='mb-6 flex flex-wrap items-center justify-between gap-4'>
        <FilterChips
          label='Onderdeel'
          options={TABS}
          value={tab}
          onChange={(value) => setParams(value === 'cases' ? {} : { tab: value }, { replace: true })}
        />
        {tab !== 'theory' && visibleCases.length > 0 && (
          <p className='text-sm text-ink-secondary' aria-live='polite'>
            {completed} van {visibleCases.length} afgerond
          </p>
        )}
      </div>

      {tab === 'theory' ? (
        <QueryBoundary queries={[theories]}>
          {() =>
            theories.data!.length === 0 ? (
              <EmptyState title='Nog geen theorie' />
            ) : (
              <div className='flex flex-col gap-3'>
                {theories.data!.map((theory) => (
                  <Card key={theory.uuid} radius='m' className='flex flex-wrap items-center justify-between gap-4'>
                    <div className='min-w-0'>
                      <h3 className='text-lg font-semibold'>{theory.name ?? 'Naamloos'}</h3>
                      <p className='line-clamp-2 text-sm text-ink-secondary'>{toPlainText(theory.description)}</p>
                      {studyTime(theory.estimated_study_time) && (
                        <p className='mt-1 text-sm text-ink-secondary'>
                          Leestijd: {studyTime(theory.estimated_study_time)}
                        </p>
                      )}
                    </div>
                    <Button component={Link} to={`/modules/${moduleId}/theory/${theory.uuid}`} variant='secondary'>
                      Lees theorie
                    </Button>
                  </Card>
                ))}
              </div>
            )
          }
        </QueryBoundary>
      ) : (
        <QueryBoundary queries={[cases]}>
          {() =>
            visibleCases.length === 0 ? (
              <EmptyState title={tab === 'tests' ? 'Nog geen eindtoets' : 'Nog geen casussen'} />
            ) : (
              <div className='flex flex-col gap-3'>
                {visibleCases.map((item) => (
                  <CaseProgressCard key={item.uuid} item={item} />
                ))}
              </div>
            )
          }
        </QueryBoundary>
      )}
    </PageContainer>
  );
}
