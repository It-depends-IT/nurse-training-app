import { useDisclosure } from '@mantine/hooks';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate, useParams } from 'react-router';
import type { CaseWithProgress } from '@/lib/types/api.ts';
import { getCase, getModule, resetCase, startCase } from '@/api/courses/courses.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import { ProgressStatus } from '@/elements/data/StatusLabel.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import RichText from '@/elements/richText/RichText.tsx';
import { confirm } from '@/lib/confirm.ts';
import {
  canStart,
  CASE_STATUS_LABELS,
  CASE_TYPE_LABELS,
  isInProgress,
  progressGroup,
  studyTime,
} from '@/lib/format/labels.ts';
import { notify } from '@/lib/notify.ts';
import { queryKeys } from '@/lib/queryKeys.ts';
import TermsModal from '@/pages/courses/components/TermsModal.tsx';
import { RESET_CONFIRMATION } from '@/pages/courses/resetConfirmation.ts';
import { useHeaderTitle } from '@/stores/headerTitle.ts';

export default function CaseIntro() {
  const { moduleId, caseId } = useParams() as { moduleId: string; caseId: string };
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [termsOpened, terms] = useDisclosure(false);

  const module = useQuery({ queryKey: queryKeys.courses.module(moduleId), queryFn: () => getModule(moduleId) });
  const item = useQuery({ queryKey: queryKeys.courses.case(moduleId, caseId), queryFn: () => getCase(moduleId, caseId) });

  useHeaderTitle(module.data?.title ? `Module - ${module.data.title}` : null);

  const start = useMutation({
    mutationFn: ({ reset }: { reset: boolean }) => (reset ? resetCase : startCase)(moduleId, caseId),
    onSuccess: async (progress) => {
      // A question cached from an earlier attempt is no longer the current one
      queryClient.removeQueries({ queryKey: queryKeys.courses.currentQuestion(moduleId, caseId) });
      queryClient.setQueryData<CaseWithProgress>(queryKeys.courses.case(moduleId, caseId), (current) =>
        current ? { ...current, progress } : current,
      );
      await queryClient.invalidateQueries({ queryKey: queryKeys.courses.cases(moduleId) });
      navigate(`/modules/${moduleId}/cases/${caseId}/play`, { state: { fresh: true } });
    },
    onError: notify.apiError,
  });

  return (
    <PageContainer title={item.data?.name ?? 'Casus'}>
      <QueryBoundary queries={[item]}>
        {() => {
          const data = item.data!;
          const status = data.progress.status;
          const inProgress = isInProgress(data.progress);
          const time = studyTime(data.estimated_study_time);

          return (
            <>
              <PageHeader
                title={data.name ?? 'Naamloze casus'}
                description={<span className='text-xs tracking-wide uppercase'>{CASE_TYPE_LABELS[data.type]}</span>}
                actions={
                  <Button variant='secondary' onClick={terms.open}>
                    Begrippenlijst
                  </Button>
                }
              />

              <div className='grid gap-6 lg:grid-cols-[minmax(0,704px)_minmax(0,376px)]'>
                <Card tone='hero' padding='lg' className='flex flex-col gap-5'>
                  <h2 className='text-2xl font-semibold'>Leerdoel</h2>
                  {data.description ? (
                    <RichText value={data.description} />
                  ) : (
                    <p>Lees de situatie, maak je keuzes en bekijk de uitleg.</p>
                  )}
                  {time && <p className='font-semibold'>Indicatieve oefenduur: {time}</p>}
                  <p className='text-sm'>
                    Oefen in je eigen tempo. Je kunt theorie raadplegen, pauzeren en de casus opnieuw proberen.
                  </p>
                </Card>

                <Card className='flex flex-col gap-4'>
                  <h2 className='font-semibold'>Jouw voortgang</h2>
                  <ProgressStatus group={progressGroup(status)} label={CASE_STATUS_LABELS[status]} />
                  {status === 'COMPLETED' && (
                    <p className='text-sm text-ink-secondary'>
                      Je hebt deze casus afgerond. Bespreek met je begeleider wat je hebt geleerd.
                    </p>
                  )}
                  {status === 'FAILED' && (
                    <p className='text-sm text-ink-secondary'>
                      Je vorige poging is gestopt bij een keuze die niet goed was. Probeer het opnieuw.
                    </p>
                  )}
                </Card>
              </div>

              <div className='mt-6 flex flex-wrap gap-3'>
                <Button component={Link} to={`/modules/${moduleId}`} variant='secondary' size='lg'>
                  Terug naar overzicht
                </Button>
                {inProgress && (
                  <Button
                    variant='secondary'
                    size='lg'
                    loading={start.isPending}
                    onClick={async () => {
                      const confirmed = await confirm({
                        title: 'Opnieuw beginnen',
                        message: 'Je begint weer bij de eerste vraag. Je voortgang in deze casus gaat verloren.',
                        confirmLabel: 'Opnieuw beginnen',
                      });
                      if (confirmed) start.mutate({ reset: true });
                    }}
                  >
                    Opnieuw beginnen
                  </Button>
                )}
                {inProgress && (
                  <Button component={Link} to={`/modules/${moduleId}/cases/${caseId}/play`} size='lg'>
                    Hervatten
                  </Button>
                )}
                {canStart(data.progress) && (
                  <Button size='lg' loading={start.isPending} onClick={() => start.mutate({ reset: false })}>
                    {status === 'NOT_STARTED' ? 'Start casus' : 'Opnieuw proberen'}
                  </Button>
                )}
                {status === 'COMPLETED' && (
                  <Button
                    size='lg'
                    loading={start.isPending}
                    onClick={async () => {
                      if (await confirm(RESET_CONFIRMATION)) start.mutate({ reset: true });
                    }}
                  >
                    Opnieuw oefenen
                  </Button>
                )}
              </div>

              <TermsModal moduleId={moduleId} caseId={caseId} opened={termsOpened} onClose={terms.close} />
            </>
          );
        }}
      </QueryBoundary>
    </PageContainer>
  );
}
