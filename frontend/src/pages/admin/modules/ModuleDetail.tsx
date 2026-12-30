import { useDisclosure } from '@mantine/hooks';
import { useState } from 'react';
import { Link, useNavigate, useParams, useSearchParams } from 'react-router';
import type { Case } from '@/lib/types/api.ts';
import { casesApi, modulesApi, questionsApi, theoriesApi } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import Badge from '@/elements/data/Badge.tsx';
import EmptyState from '@/elements/feedback/EmptyState.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import SearchInput from '@/elements/input/SearchInput.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import FilterChips from '@/elements/navigation/FilterChips.tsx';
import { can } from '@/lib/auth/permissions.ts';
import { confirm } from '@/lib/confirm.ts';
import { studyTime } from '@/lib/format/labels.ts';
import { toPlainText } from '@/lib/richText.ts';
import { ContentStatusBadge } from '@/pages/admin/ContentStatus.tsx';
import CaseFormModal from '@/pages/admin/modules/CaseFormModal.tsx';
import ModuleFormModal from '@/pages/admin/modules/ModuleFormModal.tsx';
import { bySortIndex, matches, useCmsItem, useCmsList, useCmsMutations } from '@/pages/admin/useCms.ts';
import { useCurrentUser } from '@/providers/AuthProvider.tsx';
import { useHeaderTitle } from '@/stores/headerTitle.ts';

type Tab = 'cases' | 'theory' | 'tests';

const TABS = [
  { value: 'cases' as const, label: 'Casussen' },
  { value: 'theory' as const, label: 'Theorie' },
  { value: 'tests' as const, label: 'Eindtoets' },
];

const ADD_LABELS: Record<Tab, string> = {
  cases: 'Casus toevoegen',
  theory: 'Theorie toevoegen',
  tests: 'Eindtoets toevoegen',
};

export default function ModuleDetail() {
  const { moduleId } = useParams() as { moduleId: string };
  const user = useCurrentUser();
  const navigate = useNavigate();
  const [params, setParams] = useSearchParams();
  const tab = (TABS.find((option) => option.value === params.get('tab'))?.value ?? 'cases') as Tab;
  const [search, setSearch] = useState('');
  const [moduleOpened, moduleModal] = useDisclosure(false);
  const [caseModal, setCaseModal] = useState<{ item?: Case } | null>(null);

  const module = useCmsItem('modules', modulesApi, moduleId);
  const cases = useCmsList('cases', casesApi);
  const theories = useCmsList('theories', theoriesApi, can(user, 'THEORIES'));
  const questions = useCmsList('questions', questionsApi, can(user, 'QUESTIONS'));

  const caseMutations = useCmsMutations(casesApi, { removed: 'Casus verwijderd.' });
  const theoryMutations = useCmsMutations(theoriesApi, { removed: 'Theorie verwijderd.' });
  const moduleMutations = useCmsMutations(modulesApi, { removed: 'Module verwijderd.' });

  useHeaderTitle(module.data?.title ? `Module - ${module.data.title}` : null);

  const moduleCases = (cases.data ?? []).filter((item) => item.module_uuid === moduleId).sort(bySortIndex);
  const visibleCases = moduleCases
    .filter((item) => (tab === 'tests' ? item.type === 'TEST' : item.type === 'CASE'))
    .filter((item) => matches(search, item.name, item.description));
  const visibleTheories = (theories.data ?? [])
    .filter((theory) => theory.module_uuid === moduleId && matches(search, theory.name))
    .sort(bySortIndex);

  const canWrite = tab === 'theory' ? can(user, 'THEORIES', 'WRITE') : can(user, 'CASES', 'WRITE');

  const removeCase = async (item: Case) => {
    const confirmed = await confirm({
      title: 'Casus verwijderen',
      message: `Weet je zeker dat je "${item.name}" verwijdert? De vragen, antwoorden, begrippen en de voortgang van gebruikers worden ook verwijderd.`,
      confirmLabel: 'Verwijderen',
      danger: true,
    });
    if (confirmed) caseMutations.remove.mutate(item.uuid);
  };

  const removeModule = async () => {
    const confirmed = await confirm({
      title: 'Module verwijderen',
      message: `Weet je zeker dat je "${module.data?.title}" met alle casussen en theorie verwijdert?`,
      confirmLabel: 'Verwijderen',
      danger: true,
    });
    if (confirmed) {
      await moduleMutations.remove.mutateAsync(moduleId);
      navigate('/admin/modules');
    }
  };

  return (
    <PageContainer title={module.data?.title ?? 'Module'}>
      <QueryBoundary queries={[module]}>
        {() => (
          <PageHeader
            title={
              <span className='flex flex-wrap items-center gap-3'>
                {module.data!.title ?? 'Naamloze module'}
                <ContentStatusBadge status={module.data!.status} />
              </span>
            }
            description={module.data!.description}
            actions={
              can(user, 'MODULES', 'WRITE') && (
                <>
                  <Button variant='secondary' onClick={moduleModal.open}>
                    Module bewerken
                  </Button>
                  <Button variant='danger' onClick={removeModule} loading={moduleMutations.remove.isPending}>
                    Verwijderen
                  </Button>
                </>
              )
            }
          />
        )}
      </QueryBoundary>

      <div className='mb-6 flex flex-wrap items-center justify-between gap-4'>
        <FilterChips
          label='Onderdeel'
          options={TABS}
          value={tab}
          onChange={(value) => {
            setSearch('');
            setParams(value === 'cases' ? {} : { tab: value }, { replace: true });
          }}
        />
        <div className='flex flex-wrap items-center gap-3'>
          <SearchInput
            label='Zoeken'
            placeholder={tab === 'theory' ? 'Zoek theorie' : 'Zoek een casus'}
            value={search}
            onChange={setSearch}
          />
          {canWrite && (
            <Button
              onClick={() => (tab === 'theory' ? navigate(`/admin/modules/${moduleId}/theory/new`) : setCaseModal({}))}
            >
              {ADD_LABELS[tab]}
            </Button>
          )}
        </div>
      </div>

      {tab === 'theory' ? (
        <QueryBoundary queries={[theories]}>
          {() =>
            visibleTheories.length === 0 ? (
              <EmptyState title={search ? 'Geen theorie gevonden' : 'Nog geen theorie'} />
            ) : (
              <div className='flex flex-col gap-3'>
                {visibleTheories.map((theory) => (
                  <Card key={theory.uuid} radius='m' className='flex flex-wrap items-center justify-between gap-4'>
                    <div className='min-w-0'>
                      <div className='flex flex-wrap items-center gap-3'>
                        <h2 className='text-lg font-semibold'>{theory.name ?? 'Naamloos'}</h2>
                        <ContentStatusBadge status={theory.status} />
                      </div>
                      <p className='line-clamp-2 text-sm text-ink-secondary'>{toPlainText(theory.description)}</p>
                    </div>
                    <div className='flex flex-wrap gap-2'>
                      <Button component={Link} to={`/admin/modules/${moduleId}/theory/${theory.uuid}`} size='sm'>
                        Bewerk inhoud
                      </Button>
                      {can(user, 'THEORIES', 'WRITE') && (
                        <Button
                          variant='danger'
                          size='sm'
                          onClick={async () => {
                            const confirmed = await confirm({
                              title: 'Theorie verwijderen',
                              message: `Weet je zeker dat je "${theory.name}" verwijdert?`,
                              confirmLabel: 'Verwijderen',
                              danger: true,
                            });
                            if (confirmed) theoryMutations.remove.mutate(theory.uuid);
                          }}
                        >
                          Verwijderen
                        </Button>
                      )}
                    </div>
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
              <EmptyState
                title={search ? 'Geen casussen gevonden' : tab === 'tests' ? 'Nog geen eindtoets' : 'Nog geen casussen'}
              />
            ) : (
              <div className='flex flex-col gap-3'>
                {visibleCases.map((item) => {
                  const questionCount = questions.data?.filter((question) => question.case_uuid === item.uuid).length;
                  const time = studyTime(item.estimated_study_time);
                  const incomplete = !item.start_question_uuid;

                  return (
                    <Card
                      key={item.uuid}
                      radius='m'
                      tone={incomplete ? 'warning' : 'default'}
                      className='flex flex-wrap items-center justify-between gap-4'
                    >
                      <div className='flex min-w-0 flex-col gap-1'>
                        <div className='flex flex-wrap items-center gap-3'>
                          <h2 className='text-lg font-semibold'>{item.name ?? 'Naamloze casus'}</h2>
                          <ContentStatusBadge status={item.status} />
                          {incomplete && <Badge>Geen startvraag</Badge>}
                        </div>
                        <div className='flex flex-wrap gap-x-4 text-sm text-ink-secondary'>
                          {questionCount !== undefined && (
                            <span>
                              {questionCount} {questionCount === 1 ? 'vraag' : 'vragen'}
                            </span>
                          )}
                          {time && <span>{time}</span>}
                          <span>Volgorde {item.sort_index}</span>
                        </div>
                      </div>
                      <div className='flex flex-wrap gap-2'>
                        <Button component={Link} to={`/admin/modules/${moduleId}/cases/${item.uuid}`} size='sm'>
                          Bewerk inhoud
                        </Button>
                        {can(user, 'CASES', 'WRITE') && (
                          <>
                            <Button variant='secondary' size='sm' onClick={() => setCaseModal({ item })}>
                              Bewerk gegevens
                            </Button>
                            <Button variant='danger' size='sm' onClick={() => removeCase(item)}>
                              Verwijderen
                            </Button>
                          </>
                        )}
                      </div>
                    </Card>
                  );
                })}
              </div>
            )
          }
        </QueryBoundary>
      )}

      {module.data && <ModuleFormModal opened={moduleOpened} onClose={moduleModal.close} module={module.data} />}
      <CaseFormModal
        opened={caseModal !== null}
        onClose={() => setCaseModal(null)}
        moduleId={moduleId}
        item={caseModal?.item}
        defaultType={tab === 'tests' ? 'TEST' : 'CASE'}
        nextSortIndex={moduleCases.reduce((max, item) => Math.max(max, item.sort_index + 1), 0)}
        onSaved={(saved) => !caseModal?.item && navigate(`/admin/modules/${moduleId}/cases/${saved.uuid}`)}
      />
    </PageContainer>
  );
}
