import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link, useParams, useSearchParams } from 'react-router';
import { caseToInput, casesApi, modulesApi, optionsApi, questionsApi, termsApi } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import StepPagination from '@/elements/navigation/StepPagination.tsx';
import { can } from '@/lib/auth/permissions.ts';
import { CASE_TYPE_LABELS } from '@/lib/format/labels.ts';
import { notify } from '@/lib/notify.ts';
import { queryKeys } from '@/lib/queryKeys.ts';
import CaseFlowGraph from '@/pages/admin/cases/CaseFlowGraph.tsx';
import { buildCaseQuestions, FIXED_STEPS } from '@/pages/admin/cases/caseGraph.ts';
import QuestionEditor from '@/pages/admin/cases/QuestionEditor.tsx';
import { CaseTextEditor, TermsEditor } from '@/pages/admin/cases/StepEditors.tsx';
import { ContentStatusBadge } from '@/pages/admin/ContentStatus.tsx';
import { useCmsItem, useCmsList, useCmsMutations } from '@/pages/admin/useCms.ts';
import { useCurrentUser } from '@/providers/AuthProvider.tsx';
import { useHeaderTitle } from '@/stores/headerTitle.ts';

/** "Bewerk inhoud" of a case: the flow overview with an editor for each step below it. */
export default function CaseEditor() {
  const { moduleId, caseId } = useParams() as { moduleId: string; caseId: string };
  const user = useCurrentUser();
  const queryClient = useQueryClient();
  const [params, setParams] = useSearchParams();
  const step = Math.max(0, Number(params.get('step')) || 0);
  const setStep = (next: number) => setParams(next === 0 ? {} : { step: String(next) }, { replace: true });

  const module = useCmsItem('modules', modulesApi, moduleId);
  const item = useCmsItem('cases', casesApi, caseId);
  const questions = useCmsList('questions', questionsApi);
  const options = useCmsList('options', optionsApi);
  const terms = useCmsList('terms', termsApi);

  useHeaderTitle(module.data?.title ? `Module - ${module.data.title}` : null);

  const { update } = useCmsMutations(casesApi, { saved: 'Status van de casus gewijzigd.' });

  const addQuestion = useMutation({
    mutationFn: async () => {
      const created = await questionsApi.create({
        case_uuid: caseId,
        description: null,
        type: 'MULTIPLE_CHOICE',
        option_sort_type: 'INDEX',
        image_uuid: null,
      });
      // The first question of a case is where it starts
      if (item.data && !item.data.start_question_uuid) {
        await casesApi.update(caseId, { ...caseToInput(item.data), start_question_uuid: created.uuid });
      }
      return created;
    },
    onError: notify.apiError,
    onSettled: () => queryClient.invalidateQueries({ queryKey: queryKeys.cms.all }),
  });

  return (
    <PageContainer title={item.data?.name ?? 'Casus'}>
      <QueryBoundary queries={[item, questions, options, terms]}>
        {() => {
          const data = item.data!;
          const caseQuestions = buildCaseQuestions(
            data.start_question_uuid,
            questions.data!.filter((question) => question.case_uuid === caseId),
            options.data!,
          );
          const total = FIXED_STEPS.length + caseQuestions.length;
          const current = Math.min(step, total - 1);
          const currentQuestion = caseQuestions[current - FIXED_STEPS.length];
          const stepLabel = current < FIXED_STEPS.length ? FIXED_STEPS[current] : currentQuestion.label;

          return (
            <>
              <PageHeader
                title={
                  <span className='flex flex-wrap items-center gap-3'>
                    {data.name ?? 'Naamloze casus'}
                    <ContentStatusBadge status={data.status} />
                  </span>
                }
                description={`${CASE_TYPE_LABELS[data.type]} · ${caseQuestions.length} ${caseQuestions.length === 1 ? 'vraag' : 'vragen'}`}
                actions={
                  <>
                    <Button
                      component={Link}
                      to={`/admin/modules/${moduleId}${data.type === 'TEST' ? '?tab=tests' : ''}`}
                      variant='secondary'
                    >
                      Ga terug
                    </Button>
                    {can(user, 'CASES', 'WRITE') && (
                      <Button
                        variant={data.status === 'PUBLISHED' ? 'secondary' : 'primary'}
                        loading={update.isPending}
                        onClick={() =>
                          update.mutate({
                            id: data.uuid,
                            body: {
                              ...caseToInput(data),
                              status: data.status === 'PUBLISHED' ? 'CONCEPT' : 'PUBLISHED',
                            },
                          })
                        }
                      >
                        {data.status === 'PUBLISHED' ? 'Terug naar concept' : 'Publiceren'}
                      </Button>
                    )}
                  </>
                }
              />

              <Card className='mb-6'>
                <div className='mb-4 flex flex-wrap items-center justify-between gap-3'>
                  <h2 className='text-lg font-semibold'>Verloop van de casus</h2>
                  {can(user, 'QUESTIONS', 'WRITE') && (
                    <Button
                      variant='secondary'
                      size='sm'
                      loading={addQuestion.isPending}
                      onClick={async () => {
                        await addQuestion.mutateAsync();
                        setStep(total);
                      }}
                    >
                      Vraag toevoegen
                    </Button>
                  )}
                </div>
                <CaseFlowGraph
                  questions={caseQuestions}
                  startQuestionId={data.start_question_uuid}
                  currentStep={current}
                  onSelect={setStep}
                />
              </Card>

              <h2 className='sr-only' aria-live='polite'>
                Stap {current + 1} van {total}: {stepLabel}
              </h2>

              <div className='mb-6'>
                {current === 0 && (
                  <CaseTextEditor
                    key={`${data.uuid}-description`}
                    item={data}
                    field='description'
                    title='Introductie'
                    hint='Het leerdoel van de casus, getoond voordat de deelnemer begint.'
                    readOnly={!can(user, 'CASES', 'WRITE')}
                  />
                )}
                {current === 1 && (
                  <TermsEditor
                    caseId={caseId}
                    terms={terms.data!.filter((term) => term.case_uuid === caseId)}
                    readOnly={!can(user, 'TERMS', 'WRITE')}
                  />
                )}
                {current === 2 && (
                  <CaseTextEditor
                    key={`${data.uuid}-background`}
                    item={data}
                    field='background_text'
                    title='Situatie'
                    hint='De patiëntsituatie. De deelnemer leest deze vóór de eerste vraag en kan hem tijdens de vragen teruglezen.'
                    readOnly={!can(user, 'CASES', 'WRITE')}
                  />
                )}
                {currentQuestion && (
                  <QuestionEditor
                    key={currentQuestion.question.uuid}
                    item={data}
                    current={currentQuestion}
                    questions={caseQuestions}
                    companyId={module.data?.department?.company_uuid ?? user.company_uuid}
                    readOnly={!can(user, 'QUESTIONS', 'WRITE')}
                    onDeleted={() => setStep(Math.max(0, current - 1))}
                  />
                )}
              </div>

              <StepPagination total={total} current={current} onChange={setStep} label='Stappen van de casus' />
            </>
          );
        }}
      </QueryBoundary>
    </PageContainer>
  );
}
