import { Checkbox, Modal, NumberInput, Select, Stack, TextInput, Textarea } from '@mantine/core';
import { useForm } from '@mantine/form';
import type { Module } from '@/lib/types/api.ts';
import { departmentsApi, modulesApi, type ModuleInput } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import { useCmsList, useCmsMutations } from '@/pages/admin/useCms.ts';

interface ModuleFormModalProps {
  opened: boolean;
  onClose: () => void;
  /** Edits this module; creates a new one when left out. */
  module?: Module;
  onSaved?: (module: Module) => void;
}

export default function ModuleFormModal({ opened, onClose, module, onSaved }: ModuleFormModalProps) {
  return (
    <Modal opened={opened} onClose={onClose} title={module ? 'Module bewerken' : 'Module toevoegen'} size='lg'>
      {opened && <ModuleForm module={module} onClose={onClose} onSaved={onSaved} />}
    </Modal>
  );
}

function ModuleForm({ module, onClose, onSaved }: Omit<ModuleFormModalProps, 'opened'>) {
  const departments = useCmsList('company-departments', departmentsApi);
  const { create, update } = useCmsMutations(modulesApi, { saved: 'Module opgeslagen.' });

  const form = useForm({
    mode: 'controlled',
    initialValues: {
      department_uuid: module?.department_uuid ?? '',
      title: module?.title ?? '',
      description: module?.description ?? '',
      estimated_study_time: module?.estimated_study_time ?? ('' as number | ''),
      certificate_enabled: module?.certificate_enabled ?? false,
      issue_existing_certificates: false,
    },
    validate: {
      department_uuid: (value) => (value ? null : 'Kies een afdeling.'),
      title: (value) => (value.trim() ? null : 'Vul een titel in.'),
    },
  });

  const submit = form.onSubmit(async (values) => {
    const body: ModuleInput = {
      department_uuid: values.department_uuid,
      title: values.title.trim(),
      description: values.description.trim() || null,
      estimated_study_time: values.estimated_study_time === '' ? null : values.estimated_study_time,
      certificate_enabled: values.certificate_enabled,
      ...(module && values.certificate_enabled && !module.certificate_enabled
        ? { issue_existing_certificates: values.issue_existing_certificates }
        : {}),
    };

    const saved = module ? await update.mutateAsync({ id: module.uuid, body }) : await create.mutateAsync(body);
    onSaved?.(saved);
    onClose();
  });

  return (
    <form onSubmit={submit}>
      <Stack gap='md'>
        <TextInput label='Titel' required maxLength={255} {...form.getInputProps('title')} />
        <Select
          label='Afdeling'
          required
          placeholder={departments.isPending ? 'Laden…' : 'Kies een afdeling'}
          data={(departments.data ?? []).map((department) => ({
            value: department.uuid,
            label: department.name ?? 'Naamloze afdeling',
          }))}
          searchable
          {...form.getInputProps('department_uuid')}
        />
        <Textarea label='Beschrijving' autosize minRows={3} {...form.getInputProps('description')} />
        <NumberInput
          label='Geschatte studietijd'
          description='In minuten.'
          min={0}
          allowDecimal={false}
          {...form.getInputProps('estimated_study_time')}
        />
        <Checkbox
          label='Certificaat uitreiken na het afronden van alle casussen'
          {...form.getInputProps('certificate_enabled', { type: 'checkbox' })}
        />
        {module && !module.certificate_enabled && form.values.certificate_enabled && (
          <Checkbox
            label='Ook certificaten uitreiken aan wie alle casussen al heeft afgerond'
            {...form.getInputProps('issue_existing_certificates', { type: 'checkbox' })}
          />
        )}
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
