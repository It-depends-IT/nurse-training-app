import { Modal, NumberInput, SegmentedControl, Stack, TextInput } from '@mantine/core';
import { useForm } from '@mantine/form';
import type { Case, CaseType } from '@/lib/types/api.ts';
import { caseToInput, casesApi } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import { ContentStatusField, initialStatus } from '@/pages/admin/ContentStatus.tsx';
import { useCmsMutations } from '@/pages/admin/useCms.ts';

interface CaseFormModalProps {
  opened: boolean;
  onClose: () => void;
  moduleId: string;
  /** Edits the details ("gegevens") of this case; creates a new one when left out. */
  item?: Case;
  defaultType?: CaseType;
  nextSortIndex?: number;
  onSaved?: (item: Case) => void;
}

export default function CaseFormModal({ opened, onClose, item, ...rest }: CaseFormModalProps) {
  return (
    <Modal opened={opened} onClose={onClose} title={item ? 'Gegevens bewerken' : 'Casus toevoegen'}>
      {opened && <CaseForm item={item} onClose={onClose} {...rest} />}
    </Modal>
  );
}

function CaseForm({ onClose, moduleId, item, defaultType = 'CASE', nextSortIndex = 0, onSaved }: Omit<CaseFormModalProps, 'opened'>) {
  const { create, update } = useCmsMutations(casesApi, { saved: 'Casus opgeslagen.' });

  const form = useForm({
    mode: 'controlled',
    initialValues: {
      name: item?.name ?? '',
      type: item?.type ?? defaultType,
      estimated_study_time: item?.estimated_study_time ?? ('' as number | ''),
      sort_index: item?.sort_index ?? nextSortIndex,
      status: initialStatus(item?.status),
    },
    validate: { name: (value) => (value.trim() ? null : 'Vul een naam in.') },
  });

  const submit = form.onSubmit(async (values) => {
    const changes = {
      name: values.name.trim(),
      type: values.type,
      estimated_study_time: values.estimated_study_time === '' ? null : values.estimated_study_time,
      sort_index: values.sort_index,
      status: values.status,
    };

    const saved = item
      ? await update.mutateAsync({ id: item.uuid, body: { ...caseToInput(item), ...changes } })
      : await create.mutateAsync({
          module_uuid: moduleId,
          description: null,
          background_text: null,
          start_question_uuid: null,
          ...changes,
        });
    onSaved?.(saved);
    onClose();
  });

  return (
    <form onSubmit={submit}>
      <Stack gap='md'>
        <TextInput label='Naam' required maxLength={255} data-autofocus {...form.getInputProps('name')} />
        <div>
          <p className='mb-1 text-sm font-semibold'>Soort</p>
          <SegmentedControl
            fullWidth
            data={[
              { value: 'CASE', label: 'Casus' },
              { value: 'TEST', label: 'Eindtoets' },
            ]}
            {...form.getInputProps('type')}
          />
        </div>
        <NumberInput
          label='Indicatieve oefenduur'
          description='In minuten.'
          min={0}
          allowDecimal={false}
          {...form.getInputProps('estimated_study_time')}
        />
        <NumberInput
          label='Volgorde'
          description='Casussen met een lager nummer staan eerder in de lijst.'
          min={0}
          allowDecimal={false}
          {...form.getInputProps('sort_index')}
        />
        <ContentStatusField value={form.values.status} onChange={(status) => form.setFieldValue('status', status)} />
        <div className='flex justify-end gap-3'>
          <Button variant='secondary' onClick={onClose}>
            Annuleren
          </Button>
          <Button type='submit' loading={create.isPending || update.isPending}>
            Opslaan
          </Button>
        </div>
      </Stack>
    </form>
  );
}
