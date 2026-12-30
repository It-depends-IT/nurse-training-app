import { Textarea, TextInput } from '@mantine/core';
import { IconX } from '@tabler/icons-react';
import { useState } from 'react';
import type { Case, Term } from '@/lib/types/api.ts';
import { caseToInput, casesApi, termsApi } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import RichTextEditor from '@/elements/richText/RichTextEditor.tsx';
import { confirm } from '@/lib/confirm.ts';
import { emptyToNull } from '@/lib/richText.ts';
import { useCmsMutations } from '@/pages/admin/useCms.ts';

interface CaseTextEditorProps {
  item: Case;
  field: 'description' | 'background_text';
  title: string;
  hint: string;
  readOnly: boolean;
}

/** "Introductie" (the learning goal, `description`) and "Situatie" (`background_text`) of a case. */
export function CaseTextEditor({ item, field, title, hint, readOnly }: CaseTextEditorProps) {
  const [value, setValue] = useState(item[field] ?? '');
  const { update } = useCmsMutations(casesApi, { saved: `${title} opgeslagen.` });
  const dirty = (emptyToNull(value) ?? '') !== (item[field] ?? '');

  return (
    <Card padding='lg' className='flex flex-col gap-4'>
      <div>
        <h2 className='text-2xl font-semibold'>{title}</h2>
        <p className='text-sm text-ink-secondary'>{hint}</p>
      </div>
      <RichTextEditor
        label={title}
        value={value}
        onChange={setValue}
        tone={field === 'description' ? 'hero' : 'default'}
        minHeight={280}
      />
      {!readOnly && (
        <div className='flex justify-end'>
          <Button
            disabled={!dirty}
            loading={update.isPending}
            onClick={() =>
              update.mutate({ id: item.uuid, body: { ...caseToInput(item), [field]: emptyToNull(value) } })
            }
          >
            Opslaan
          </Button>
        </div>
      )}
    </Card>
  );
}

/** "Begrippenlijst": the glossary a trainee can open during the case. */
export function TermsEditor({ caseId, terms, readOnly }: { caseId: string; terms: Term[]; readOnly: boolean }) {
  const { create } = useCmsMutations(termsApi, { saved: 'Begrip toegevoegd.' });
  const [draft, setDraft] = useState({ term: '', description: '' });

  return (
    <Card padding='lg' className='flex flex-col gap-4'>
      <div>
        <h2 className='text-2xl font-semibold'>Begrippenlijst</h2>
        <p className='text-sm text-ink-secondary'>Begrippen die de deelnemer tijdens de casus kan opzoeken.</p>
      </div>

      {terms.length === 0 && <p className='text-sm text-ink-secondary'>Nog geen begrippen.</p>}
      {[...terms]
        .sort((a, b) => (a.term ?? '').localeCompare(b.term ?? ''))
        .map((term) => (
          <TermRow key={term.uuid} term={term} readOnly={readOnly} />
        ))}

      {!readOnly && (
        <form
          className='flex flex-col gap-3 rounded-[var(--radius-s)] border border-dashed border-line p-4'
          onSubmit={async (event) => {
            event.preventDefault();
            await create.mutateAsync({
              case_uuid: caseId,
              term: draft.term.trim(),
              description: draft.description.trim() || null,
            });
            setDraft({ term: '', description: '' });
          }}
        >
          <TextInput
            label='Nieuw begrip'
            maxLength={255}
            value={draft.term}
            onChange={(event) => setDraft({ ...draft, term: event.currentTarget.value })}
          />
          <Textarea
            label='Uitleg'
            autosize
            minRows={2}
            value={draft.description}
            onChange={(event) => setDraft({ ...draft, description: event.currentTarget.value })}
          />
          <div className='flex justify-end'>
            <Button type='submit' variant='secondary' disabled={!draft.term.trim()} loading={create.isPending}>
              Begrip toevoegen
            </Button>
          </div>
        </form>
      )}
    </Card>
  );
}

function TermRow({ term, readOnly }: { term: Term; readOnly: boolean }) {
  const { update, remove } = useCmsMutations(termsApi, { saved: 'Begrip opgeslagen.' });
  const [values, setValues] = useState({ term: term.term ?? '', description: term.description ?? '' });
  const dirty = values.term !== (term.term ?? '') || values.description !== (term.description ?? '');

  return (
    <div className='grid gap-3 border-b border-line-subtle pb-4 sm:grid-cols-[240px_1fr_auto]'>
      <TextInput
        aria-label='Begrip'
        maxLength={255}
        readOnly={readOnly}
        value={values.term}
        onChange={(event) => setValues({ ...values, term: event.currentTarget.value })}
      />
      <Textarea
        aria-label={`Uitleg van ${term.term}`}
        autosize
        minRows={1}
        readOnly={readOnly}
        value={values.description}
        onChange={(event) => setValues({ ...values, description: event.currentTarget.value })}
      />
      {!readOnly && (
        <div className='flex items-start gap-2'>
          <Button
            size='md'
            disabled={!dirty || !values.term.trim()}
            loading={update.isPending}
            onClick={() =>
              update.mutate({
                id: term.uuid,
                body: { case_uuid: term.case_uuid, term: values.term.trim(), description: values.description.trim() || null },
              })
            }
          >
            Opslaan
          </Button>
          <Button
            variant='danger'
            size='md'
            aria-label={`${term.term} verwijderen`}
            loading={remove.isPending}
            onClick={async () => {
              if (await confirm({ title: 'Begrip verwijderen', message: `"${term.term}" verwijderen?`, confirmLabel: 'Verwijderen', danger: true })) {
                remove.mutate(term.uuid);
              }
            }}
          >
            <IconX size={18} aria-hidden />
          </Button>
        </div>
      )}
    </div>
  );
}
