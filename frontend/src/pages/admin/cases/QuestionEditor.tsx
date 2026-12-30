import { Alert, Select, SegmentedControl, Switch, Textarea, TextInput } from '@mantine/core';
import { IconArrowDown, IconArrowUp, IconX } from '@tabler/icons-react';
import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import type { Asset, Case, Option, OptionSortType, QuestionType } from '@/lib/types/api.ts';
import { caseToInput, casesApi, optionsApi, optionToInput, questionsApi } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import Badge from '@/elements/data/Badge.tsx';
import ImageField, { type ImageValue } from '@/elements/input/ImageField.tsx';
import RichTextEditor from '@/elements/richText/RichTextEditor.tsx';
import { confirm } from '@/lib/confirm.ts';
import { QUESTION_TYPE_LABELS } from '@/lib/format/labels.ts';
import { notify } from '@/lib/notify.ts';
import { queryKeys } from '@/lib/queryKeys.ts';
import { emptyToNull } from '@/lib/richText.ts';
import type { CaseQuestion } from '@/pages/admin/cases/caseGraph.ts';
import { useCmsMutations } from '@/pages/admin/useCms.ts';

const END = 'end';
const NEW = 'new';

function toImage(uuid: string | null, asset: Asset | undefined): ImageValue | null {
  return uuid ? { uuid, url: asset?.url } : null;
}

interface QuestionEditorProps {
  item: Case;
  current: CaseQuestion;
  questions: CaseQuestion[];
  /** Uploaded images belong to this company. */
  companyId: string;
  readOnly: boolean;
  onDeleted: () => void;
}

export default function QuestionEditor({ item, current, questions, companyId, readOnly, onDeleted }: QuestionEditorProps) {
  const { question, options } = current;
  const isStart = item.start_question_uuid === question.uuid;

  const questionMutations = useCmsMutations(questionsApi, { saved: 'Vraag opgeslagen.', removed: 'Vraag verwijderd.' });
  const caseMutations = useCmsMutations(casesApi, { saved: 'Startvraag ingesteld.' });
  const optionMutations = useCmsMutations(optionsApi, { saved: 'Antwoord toegevoegd.' });

  const [values, setValues] = useState({
    description: question.description ?? '',
    type: question.type,
    option_sort_type: question.option_sort_type,
    image: toImage(question.image_uuid, question.image),
  });
  const multiple = values.type === 'MULTIPLE_ANSWER';
  const dirty =
    (emptyToNull(values.description) ?? '') !== (question.description ?? '') ||
    values.type !== question.type ||
    values.option_sort_type !== question.option_sort_type ||
    (values.image?.uuid ?? null) !== question.image_uuid;

  const save = () =>
    questionMutations.update.mutate({
      id: question.uuid,
      body: {
        case_uuid: question.case_uuid,
        description: emptyToNull(values.description),
        type: values.type,
        option_sort_type: values.option_sort_type,
        image_uuid: values.image?.uuid ?? null,
      },
    });

  const remove = async () => {
    const confirmed = await confirm({
      title: 'Vraag verwijderen',
      message:
        'De vraag en haar antwoorden worden verwijderd. Antwoorden die naar deze vraag verwijzen ronden de casus voortaan af.',
      confirmLabel: 'Verwijderen',
      danger: true,
    });
    if (confirmed) {
      await questionMutations.remove.mutateAsync(question.uuid);
      onDeleted();
    }
  };

  const addOption = () =>
    optionMutations.create.mutate({
      question_uuid: question.uuid,
      text: values.type === 'TRUE_FALSE' && options.length < 2 ? (options.length === 0 ? 'Goed' : 'Fout') : null,
      explanation: null,
      is_correct: options.length === 0,
      ends_case: false,
      next_question_uuid: null,
      image_uuid: null,
      sort_index: options.reduce((max, option) => Math.max(max, option.sort_index + 1), 0),
    });

  return (
    <div className='flex flex-col gap-6'>
      <Card padding='lg' className='flex flex-col gap-4'>
        <div className='flex flex-wrap items-center justify-between gap-3'>
          <div className='flex flex-wrap items-center gap-3'>
            <h2 className='text-2xl font-semibold'>{current.label}</h2>
            {isStart && <Badge tone='success'>Startvraag</Badge>}
            {current.depth === null && <Badge tone='danger'>Niet bereikbaar</Badge>}
          </div>
          {!readOnly && (
            <div className='flex flex-wrap gap-2'>
              {!isStart && (
                <Button
                  variant='secondary'
                  size='sm'
                  loading={caseMutations.update.isPending}
                  onClick={() =>
                    caseMutations.update.mutate({
                      id: item.uuid,
                      body: { ...caseToInput(item), start_question_uuid: question.uuid },
                    })
                  }
                >
                  Maak startvraag
                </Button>
              )}
              <Button variant='danger' size='sm' onClick={remove} loading={questionMutations.remove.isPending}>
                Vraag verwijderen
              </Button>
            </div>
          )}
        </div>

        {current.depth === null && (
          <Alert color='yellow'>
            Deelnemers komen nooit bij deze vraag. Laat een antwoord van een andere vraag ernaar verwijzen, of maak hem de
            startvraag.
          </Alert>
        )}

        <div>
          <p className='mb-2 text-sm font-semibold'>Vraag</p>
          <RichTextEditor
            label='Vraag'
            value={values.description}
            onChange={(description) => setValues((state) => ({ ...state, description }))}
            minHeight={140}
          />
        </div>

        <ImageField
          label='Afbeelding bij de vraag'
          value={values.image}
          onChange={(image) => setValues((state) => ({ ...state, image }))}
          companyId={companyId}
          collection='questions'
          readOnly={readOnly}
        />

        <div className='flex flex-wrap gap-6'>
          <Select
            label='Soort vraag'
            readOnly={readOnly}
            allowDeselect={false}
            data={(Object.keys(QUESTION_TYPE_LABELS) as QuestionType[]).map((type) => ({
              value: type,
              label: QUESTION_TYPE_LABELS[type],
            }))}
            value={values.type}
            onChange={(type) => type && setValues({ ...values, type: type as QuestionType })}
          />
          <div>
            <p className='mb-1 text-sm font-semibold'>Volgorde van de antwoorden</p>
            <SegmentedControl
              readOnly={readOnly}
              data={[
                { value: 'INDEX', label: 'Vast' },
                { value: 'RANDOM', label: 'Willekeurig' },
              ]}
              value={values.option_sort_type}
              onChange={(value) => setValues({ ...values, option_sort_type: value as OptionSortType })}
            />
          </div>
        </div>

        {!readOnly && (
          <div className='flex justify-end'>
            <Button disabled={!dirty} loading={questionMutations.update.isPending} onClick={save}>
              Vraag opslaan
            </Button>
          </div>
        )}
      </Card>

      <section aria-labelledby='options-title' className='flex flex-col gap-4'>
        <div className='flex flex-wrap items-center justify-between gap-3'>
          <div>
            <h2 id='options-title' className='text-xl font-semibold'>
              Antwoorden
            </h2>
            <p className='text-sm text-ink-secondary'>
              {multiple
                ? 'De deelnemer moet precies alle goede antwoorden kiezen; anders eindigt de casus. Het eerste goede antwoord bepaalt hoe het verdergaat.'
                : 'Een fout antwoord beëindigt de casus en toont de uitleg. Een goed antwoord gaat verder naar de gekozen vraag of rondt de casus af.'}
            </p>
          </div>
          {!readOnly && (
            <Button variant='secondary' onClick={addOption} loading={optionMutations.create.isPending}>
              Antwoord toevoegen
            </Button>
          )}
        </div>

        {options.length === 0 && (
          <Alert color='yellow'>Deze vraag heeft nog geen antwoorden. Deelnemers kunnen hier niet verder.</Alert>
        )}
        {options.length > 0 && !options.some((option) => option.is_correct) && (
          <Alert color='yellow'>Geen enkel antwoord is goed: deelnemers kunnen deze casus nooit afronden.</Alert>
        )}

        {options.map((option, index) => (
          <OptionCard
            key={option.uuid}
            option={option}
            previous={options[index - 1]}
            next={options[index + 1]}
            caseId={item.uuid}
            companyId={companyId}
            withImage={values.type === 'IMAGE'}
            deciding={!multiple || option === options.find((other) => other.is_correct)}
            questions={questions.filter((other) => other.question.uuid !== question.uuid)}
            readOnly={readOnly}
          />
        ))}
      </section>
    </div>
  );
}

interface OptionCardProps {
  option: Option;
  previous?: Option;
  next?: Option;
  caseId: string;
  companyId: string;
  withImage: boolean;
  /** Whether the target of this option is used; only that of the first correct one is when there are several. */
  deciding: boolean;
  questions: CaseQuestion[];
  readOnly: boolean;
}

function OptionCard({
  option,
  previous,
  next,
  caseId,
  companyId,
  withImage,
  deciding,
  questions,
  readOnly,
}: OptionCardProps) {
  const queryClient = useQueryClient();
  const { remove } = useCmsMutations(optionsApi);
  const [saving, setSaving] = useState(false);
  const initialTarget = option.ends_case || !option.next_question_uuid ? END : option.next_question_uuid;
  const [values, setValues] = useState({
    text: option.text ?? '',
    explanation: option.explanation ?? '',
    is_correct: option.is_correct,
    target: initialTarget,
    image: toImage(option.image_uuid, option.image),
  });
  const dirty =
    values.text !== (option.text ?? '') ||
    values.explanation !== (option.explanation ?? '') ||
    values.is_correct !== option.is_correct ||
    (values.image?.uuid ?? null) !== option.image_uuid ||
    (values.is_correct && values.target !== initialTarget);

  const save = async () => {
    setSaving(true);
    try {
      let target = values.target;
      if (values.is_correct && target === NEW) {
        // A new, empty question to continue with
        const created = await questionsApi.create({
          case_uuid: caseId,
          description: null,
          type: 'MULTIPLE_CHOICE',
          option_sort_type: 'INDEX',
          image_uuid: null,
        });
        target = created.uuid;
        setValues((state) => ({ ...state, target: created.uuid }));
      }

      await optionsApi.update(option.uuid, {
        ...optionToInput(option),
        text: values.text.trim() || null,
        explanation: values.explanation.trim() || null,
        is_correct: values.is_correct,
        image_uuid: values.image?.uuid ?? null,
        ends_case: values.is_correct && target === END,
        next_question_uuid: values.is_correct && target !== END ? target : null,
      });
      notify.success('Antwoord opgeslagen.');
    } catch (error) {
      notify.apiError(error);
    } finally {
      setSaving(false);
      queryClient.invalidateQueries({ queryKey: queryKeys.cms.all });
    }
  };

  const swap = async (other: Option) => {
    // Equal sort indexes can't be swapped; spread them out first
    const [mine, theirs] =
      other.sort_index === option.sort_index
        ? other === previous
          ? [option.sort_index - 1, option.sort_index]
          : [option.sort_index + 1, option.sort_index]
        : [other.sort_index, option.sort_index];
    await Promise.all([
      optionsApi.update(option.uuid, { ...optionToInput(option), sort_index: mine }),
      optionsApi.update(other.uuid, { ...optionToInput(other), sort_index: theirs }),
    ]).catch(notify.apiError);
    queryClient.invalidateQueries({ queryKey: queryKeys.cms.all });
  };

  return (
    <Card radius='m' tone={values.is_correct ? 'success' : 'default'} className='flex flex-col gap-4'>
      <div className='flex flex-wrap items-center justify-between gap-3'>
        <Switch
          label={values.is_correct ? 'Goed antwoord' : 'Fout antwoord'}
          checked={values.is_correct}
          disabled={readOnly}
          color='green'
          onChange={(event) => setValues({ ...values, is_correct: event.currentTarget.checked })}
        />
        {!readOnly && (
          <div className='flex gap-1'>
            <Button variant='subtle' size='sm' aria-label='Omhoog' disabled={!previous} onClick={() => previous && swap(previous)}>
              <IconArrowUp size={18} aria-hidden />
            </Button>
            <Button variant='subtle' size='sm' aria-label='Omlaag' disabled={!next} onClick={() => next && swap(next)}>
              <IconArrowDown size={18} aria-hidden />
            </Button>
            <Button
              variant='subtle'
              size='sm'
              aria-label='Antwoord verwijderen'
              className='text-danger'
              loading={remove.isPending}
              onClick={async () => {
                if (await confirm({ title: 'Antwoord verwijderen', message: 'Dit antwoord verwijderen?', confirmLabel: 'Verwijderen', danger: true })) {
                  remove.mutate(option.uuid);
                }
              }}
            >
              <IconX size={18} color='var(--color-status-danger)' aria-hidden />
            </Button>
          </div>
        )}
      </div>

      <TextInput
        label='Antwoord'
        readOnly={readOnly}
        value={values.text}
        onChange={(event) => setValues({ ...values, text: event.currentTarget.value })}
      />
      {(withImage || values.image) && (
        <ImageField
          label='Afbeelding bij het antwoord'
          value={values.image}
          onChange={(image) => setValues((state) => ({ ...state, image }))}
          companyId={companyId}
          collection='options'
          readOnly={readOnly}
        />
      )}
      <Textarea
        label='Uitleg'
        description='Getoond nadat de deelnemer dit antwoord heeft gekozen: waarom het goed of fout is.'
        autosize
        minRows={2}
        readOnly={readOnly}
        value={values.explanation}
        onChange={(event) => setValues({ ...values, explanation: event.currentTarget.value })}
      />

      {values.is_correct ? (
        <Select
          label='Gaat verder naar'
          description={deciding ? undefined : 'Telt alleen als dit het eerste goede antwoord is.'}
          readOnly={readOnly}
          allowDeselect={false}
          data={[
            { value: END, label: 'Casus afgerond' },
            ...questions.map((other) => ({ value: other.question.uuid, label: other.label })),
            ...(readOnly ? [] : [{ value: NEW, label: '+ Nieuwe vraag' }]),
          ]}
          value={values.target}
          onChange={(target) => target && setValues({ ...values, target })}
        />
      ) : (
        <p className='text-sm'>
          <span className='font-semibold'>Gaat verder naar:</span> Casus beëindigd
        </p>
      )}

      {!readOnly && (
        <div className='flex justify-end'>
          <Button disabled={!dirty} loading={saving} onClick={save}>
            Antwoord opslaan
          </Button>
        </div>
      )}
    </Card>
  );
}
