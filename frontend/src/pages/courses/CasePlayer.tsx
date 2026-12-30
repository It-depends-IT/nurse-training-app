import { Alert, Modal } from '@mantine/core';
import { useDisclosure } from '@mantine/hooks';
import { IconCheck } from '@tabler/icons-react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { Link, Navigate, useLocation, useNavigate, useParams } from 'react-router';
import type { CaseWithProgress, Module, QuestionWithOptions, UserCaseProgress } from '@/lib/types/api.ts';
import { getCase, getCurrentQuestion, getModule, resetCase, startCase, submitQuestion } from '@/api/courses/courses.ts';
import completedIcon from '@/assets/icons/casus-afgerond.svg';
import endedIcon from '@/assets/icons/casus-beeindigd.svg';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import RichText from '@/elements/richText/RichText.tsx';
import { confirm } from '@/lib/confirm.ts';
import { isInProgress } from '@/lib/format/labels.ts';
import { notify } from '@/lib/notify.ts';
import { queryKeys } from '@/lib/queryKeys.ts';
import { toPlainText } from '@/lib/richText.ts';
import ChoiceCard from '@/pages/courses/components/ChoiceCard.tsx';
import TermsModal from '@/pages/courses/components/TermsModal.tsx';
import TheoryDrawer from '@/pages/courses/components/TheoryDrawer.tsx';
import { RESET_CONFIRMATION } from '@/pages/courses/resetConfirmation.ts';
import { useHeaderTitle } from '@/stores/headerTitle.ts';

interface Outcome {
  type: 'completed' | 'failed';
  /** Feedback on the last answer. */
  explanation: string | null;
}

/** One answered question of this attempt. */
interface RouteStep {
  question: string;
  choice: string;
}

export default function CasePlayer() {
  const { moduleId, caseId } = useParams() as { moduleId: string; caseId: string };
  const location = useLocation();
  const queryClient = useQueryClient();

  const module = useQuery({ queryKey: queryKeys.courses.module(moduleId), queryFn: () => getModule(moduleId) });
  const item = useQuery({
    queryKey: queryKeys.courses.case(moduleId, caseId),
    queryFn: () => getCase(moduleId, caseId),
  });

  // Freshly started cases open on the situation; a resumed case goes straight to its current question
  const [showSituation, setShowSituation] = useState(() => !!(location.state as { fresh?: boolean } | null)?.fresh);
  const [outcome, setOutcome] = useState<Outcome | null>(null);
  const [route, setRoute] = useState<RouteStep[]>([]);
  // Feedback on the previous answer, shown above the question that follows it
  const [feedback, setFeedback] = useState<string | null>(null);

  useHeaderTitle(module.data?.title ? `Module - ${module.data.title}` : null);

  const restart = (progress: UserCaseProgress) => {
    queryClient.removeQueries({ queryKey: queryKeys.courses.currentQuestion(moduleId, caseId) });
    queryClient.setQueryData<CaseWithProgress>(queryKeys.courses.case(moduleId, caseId), (current) =>
      current ? { ...current, progress } : current,
    );
    queryClient.invalidateQueries({ queryKey: queryKeys.courses.cases(moduleId) });
    setOutcome(null);
    setRoute([]);
    setFeedback(null);
    setShowSituation(true);
  };

  return (
    <PageContainer title={item.data?.name ?? 'Casus'}>
      <QueryBoundary queries={[item]}>
        {() => {
          const data = item.data!;

          if (outcome) {
            return (
              <CaseOutcome outcome={outcome} route={route} item={data} module={module.data} onRestarted={restart} />
            );
          }

          if (data.progress.status === 'COMPLETED') {
            return (
              <CaseOutcome
                outcome={{ type: 'completed', explanation: null }}
                route={[]}
                item={data}
                module={module.data}
                onRestarted={restart}
              />
            );
          }

          if (!isInProgress(data.progress)) {
            return <Navigate to={`/modules/${moduleId}/cases/${caseId}`} replace />;
          }

          if (showSituation && data.background_text) {
            return <Situation item={data} onContinue={() => setShowSituation(false)} />;
          }

          return (
            <QuestionStep
              item={data}
              questionNumber={route.length + 1}
              previousCorrect={route.length > 0}
              feedback={feedback}
              onAnswered={(step, response) => {
                setRoute((current) => [...current, step]);
                setFeedback(response.explanation ?? null);

                if (response.next_question) {
                  queryClient.setQueryData(queryKeys.courses.currentQuestion(moduleId, caseId), response.next_question);
                } else {
                  setOutcome({
                    type: response.correct ? 'completed' : 'failed',
                    explanation: response.explanation ?? null,
                  });
                }

                queryClient.setQueryData<CaseWithProgress>(queryKeys.courses.case(moduleId, caseId), (current) =>
                  current ? { ...current, progress: response.progress } : current,
                );
                queryClient.invalidateQueries({ queryKey: queryKeys.courses.cases(moduleId) });
                queryClient.invalidateQueries({ queryKey: queryKeys.courses.certificates });
              }}
            />
          );
        }}
      </QueryBoundary>
    </PageContainer>
  );
}

function Situation({ item, onContinue }: { item: CaseWithProgress; onContinue: () => void }) {
  return (
    <>
      <p className='mb-1 text-sm text-ink-secondary'>{item.name}</p>
      <h1 className='mb-6 text-[2rem] leading-10 font-bold'>Situatie</h1>
      <Card padding='lg' className='max-w-3xl'>
        <RichText value={item.background_text} />
      </Card>
      <div className='mt-6'>
        <Button size='lg' onClick={onContinue} autoFocus>
          Naar de eerste vraag
        </Button>
      </div>
    </>
  );
}

interface QuestionStepProps {
  item: CaseWithProgress;
  questionNumber: number;
  /** Whether the user got here by answering a previous question correctly. */
  previousCorrect: boolean;
  /** Feedback on that previous answer, when it has any. */
  feedback: string | null;
  onAnswered: (step: RouteStep, response: Awaited<ReturnType<typeof submitQuestion>>) => void;
}

function QuestionStep({ item, questionNumber, previousCorrect, feedback, onAnswered }: QuestionStepProps) {
  const moduleId = item.module_uuid;
  const caseId = item.uuid;
  const navigate = useNavigate();
  const [selected, setSelected] = useState<string[]>([]);
  const [termsOpened, terms] = useDisclosure(false);
  const [theoryOpened, theory] = useDisclosure(false);
  const [pauseOpened, pause] = useDisclosure(false);

  const question = useQuery({
    queryKey: queryKeys.courses.currentQuestion(moduleId, caseId),
    queryFn: () => getCurrentQuestion(moduleId, caseId),
    // a shuffled option order must not change while the user is reading it
    staleTime: Infinity,
  });

  const submit = useMutation({
    mutationFn: ({ current, optionIds }: { current: QuestionWithOptions; optionIds: string[] }) =>
      submitQuestion(moduleId, caseId, current.uuid, optionIds),
    onSuccess: (response, { current, optionIds }) => {
      const choice = (current.options ?? [])
        .filter((option) => optionIds.includes(option.uuid))
        .map((option) => option.text ?? 'Afbeelding')
        .join(', ');
      setSelected([]);
      onAnswered({ question: toPlainText(current.description), choice }, response);
    },
    onError: notify.apiError,
  });

  return (
    <>
      <div className='mb-6 flex flex-wrap gap-3'>
        <Button variant='secondary' onClick={theory.open}>
          Theorie
        </Button>
        <Button variant='secondary' onClick={terms.open}>
          Begrippen
        </Button>
      </div>

      <QueryBoundary queries={[question]}>
        {() => {
          const current = question.data!;
          const options = current.options ?? [];
          const multiple = current.type === 'MULTIPLE_ANSWER';

          return (
            <div className='grid gap-6 lg:grid-cols-[minmax(0,1fr)_320px]'>
              <section aria-labelledby='question-title'>
                {previousCorrect && feedback && (
                  <Card radius='m' tone='success' className='mb-4' role='status'>
                    <p className='mb-1 flex items-center gap-2 font-semibold text-success'>
                      <IconCheck size={18} aria-hidden />
                      Goed gekozen
                    </p>
                    <RichText value={feedback} className='text-sm' />
                  </Card>
                )}
                {previousCorrect && !feedback && (
                  <p
                    role='status'
                    className='mb-3 inline-flex items-center gap-2 rounded-full bg-[#e8f3e7] px-3 py-1 text-sm font-semibold text-success'
                  >
                    <IconCheck size={16} aria-hidden />
                    Goed gekozen. Op naar de volgende vraag.
                  </p>
                )}
                <p className='text-sm text-ink-secondary'>
                  {item.name} · Vraag {questionNumber}
                </p>
                <h1 id='question-title' className='mt-1 mb-2 text-2xl font-semibold'>
                  Wat doe je?
                </h1>
                <RichText value={current.description} className='mb-2' />
                {current.image?.url && (
                  <img
                    src={current.image.url}
                    alt='Afbeelding bij de vraag'
                    className='mb-4 max-h-[420px] max-w-full rounded-[var(--radius-s)] border border-line'
                  />
                )}
                <p className='mb-5 text-sm text-ink-secondary'>
                  {multiple
                    ? 'Kies alle juiste antwoorden en bevestig je keuze. Mis je er een of kies je een verkeerde, dan stopt de casus en krijg je uitleg.'
                    : 'Kies één antwoord en bevestig je keuze. Bij een verkeerde keuze stopt de casus en krijg je uitleg.'}
                </p>

                <div
                  role={multiple ? 'group' : 'radiogroup'}
                  aria-labelledby='question-title'
                  className='grid gap-4 sm:grid-cols-2'
                >
                  {options.map((option) => (
                    <ChoiceCard
                      key={option.uuid}
                      text={option.text}
                      imageUrl={option.image?.url}
                      multiple={multiple}
                      selected={selected.includes(option.uuid)}
                      disabled={submit.isPending}
                      onSelect={() =>
                        setSelected((ids) => {
                          if (!multiple) return [option.uuid];
                          return ids.includes(option.uuid)
                            ? ids.filter((id) => id !== option.uuid)
                            : [...ids, option.uuid];
                        })
                      }
                    />
                  ))}
                </div>

                {options.length === 0 && (
                  <Alert color='yellow' mt='md'>
                    Deze vraag heeft nog geen antwoorden. Neem contact op met je begeleider.
                  </Alert>
                )}

                <div className='mt-6'>
                  <Button
                    size='lg'
                    disabled={selected.length === 0}
                    loading={submit.isPending}
                    onClick={() => submit.mutate({ current, optionIds: selected })}
                  >
                    Bevestig keuze
                  </Button>
                </div>
              </section>

              <aside className='flex flex-col gap-4'>
                {item.background_text && (
                  <Card>
                    <h2 className='mb-2 font-semibold'>Patiëntinformatie</h2>
                    <RichText value={item.background_text} className='text-sm text-ink-secondary' />
                  </Card>
                )}
                <Card className='bg-line-subtle'>
                  <h2 className='mb-2 font-semibold'>Even weg?</h2>
                  <p className='mb-3 text-sm text-ink-secondary'>
                    Je voortgang wordt bewaard. Je gaat later verder vanaf deze vraag.
                  </p>
                  <Button variant='secondary' onClick={pause.open}>
                    Onderbreken
                  </Button>
                </Card>
              </aside>
            </div>
          );
        }}
      </QueryBoundary>

      <Modal opened={pauseOpened} onClose={pause.close} title='Wil je de casus onderbreken?'>
        <p className='mb-5'>Je voortgang wordt bewaard bij deze vraag. Wanneer je verdergaat, begin je hier weer.</p>
        <div className='flex flex-wrap gap-3'>
          <Button variant='secondary' onClick={pause.close}>
            Annuleren
          </Button>
          <Button onClick={() => navigate(`/modules/${moduleId}`)}>Bewaren en stoppen</Button>
        </div>
      </Modal>

      <TermsModal moduleId={moduleId} caseId={caseId} opened={termsOpened} onClose={terms.close} />
      <TheoryDrawer moduleId={moduleId} opened={theoryOpened} onClose={theory.close} />
    </>
  );
}

interface CaseOutcomeProps {
  outcome: Outcome;
  route: RouteStep[];
  item: CaseWithProgress;
  module: Module | undefined;
  onRestarted: (progress: UserCaseProgress) => void;
}

function CaseOutcome({ outcome, route, item, module, onRestarted }: CaseOutcomeProps) {
  const moduleId = item.module_uuid;
  const restart = useMutation({
    // A completed case can't be started again, only reset
    mutationFn: () => (outcome.type === 'completed' ? resetCase(moduleId, item.uuid) : startCase(moduleId, item.uuid)),
    onSuccess: onRestarted,
    onError: notify.apiError,
  });

  if (outcome.type === 'failed') {
    return (
      <>
        <h1 className='mb-6 flex items-center gap-3 text-[2rem] leading-10 font-bold'>
          <img src={endedIcon} alt='' width={24} height={24} />
          Casus beëindigd
        </h1>
        <div className='grid gap-6 lg:grid-cols-2'>
          <Card padding='lg'>
            <h2 className='mb-3 text-lg font-semibold'>Uitleg</h2>
            {outcome.explanation ? (
              <RichText value={outcome.explanation} />
            ) : (
              <p>Deze keuze was niet de juiste stap in deze situatie.</p>
            )}
            {route.length > 0 && (
              <p className='mt-4 text-sm font-semibold'>Jouw keuze: {route[route.length - 1].choice}</p>
            )}
          </Card>
          <Card padding='lg' className='bg-line-subtle'>
            <h2 className='mb-3 text-lg font-semibold'>Aandachtspunten</h2>
            <ul className='list-disc pl-5'>
              <li>Welke signalen vielen je op?</li>
              <li>Waarom koos je deze stap?</li>
              <li>Wat zou je de volgende keer anders doen?</li>
            </ul>
          </Card>
        </div>
        <div className='mt-6 flex flex-wrap gap-3'>
          <Button component={Link} to={`/modules/${moduleId}`} variant='secondary' size='lg'>
            Andere casus kiezen
          </Button>
          <Button size='lg' loading={restart.isPending} onClick={() => restart.mutate()}>
            Opnieuw proberen
          </Button>
        </div>
      </>
    );
  }

  return (
    <>
      <h1 className='mb-2 flex items-center gap-3 text-[2rem] leading-10 font-bold'>
        <img src={completedIcon} alt='' width={24} height={24} />
        Casus afgerond
      </h1>
      <p className='mb-6 text-ink-secondary'>
        Je hebt de oefenroute doorlopen. Bespreek wat je hebt geleerd met je begeleider.
      </p>
      {outcome.explanation && (
        <Card radius='m' tone='success' className='mb-6'>
          <h2 className='mb-1 font-semibold text-success'>Uitleg bij je laatste antwoord</h2>
          <RichText value={outcome.explanation} />
        </Card>
      )}
      <div className='grid gap-6 lg:grid-cols-2'>
        <Card padding='lg'>
          <h2 className='mb-3 text-lg font-semibold'>Jouw route</h2>
          {route.length > 0 ? (
            <ol className='flex list-decimal flex-col gap-2 pl-5'>
              {route.map((step, index) => (
                <li key={index}>
                  {step.question && <span className='block text-sm text-ink-secondary'>{step.question}</span>}
                  {step.choice}
                </li>
              ))}
            </ol>
          ) : (
            <ol className='list-decimal pl-5'>
              <li>De patiëntsituatie gelezen</li>
              <li>Je keuzes gemaakt</li>
              <li>De casus succesvol afgerond</li>
            </ol>
          )}
        </Card>
        <Card padding='lg' className='bg-line-subtle'>
          <h2 className='mb-3 text-lg font-semibold'>Aandachtspunten</h2>
          <ul className='list-disc pl-5'>
            <li>Welke signalen vielen je op?</li>
            <li>Waarom koos je deze eerste stap?</li>
            <li>Wat zou je de volgende keer anders doen?</li>
          </ul>
          {module?.certificate_enabled && (
            <p className='mt-4 text-sm'>
              Rond je alle casussen van deze module af, dan ontvang je een certificaat per e-mail en onder{' '}
              <Link to='/certificates' className='text-brand underline'>
                Certificaten
              </Link>
              .
            </p>
          )}
        </Card>
      </div>
      <div className='mt-6 flex flex-wrap gap-3'>
        <Button
          variant='secondary'
          size='lg'
          loading={restart.isPending}
          onClick={async () => {
            if (await confirm(RESET_CONFIRMATION)) restart.mutate();
          }}
        >
          Opnieuw oefenen
        </Button>
        <Button component={Link} to={`/modules/${moduleId}`} size='lg'>
          Andere casus kiezen
        </Button>
      </div>
    </>
  );
}
