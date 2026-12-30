import { NumberInput, TextInput } from '@mantine/core';
import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router';
import { type EditableContentStatus, modulesApi, theoriesApi, type TheoryInput } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import RichTextEditor from '@/elements/richText/RichTextEditor.tsx';
import { can } from '@/lib/auth/permissions.ts';
import { queryKeys } from '@/lib/queryKeys.ts';
import { emptyToNull } from '@/lib/richText.ts';
import { useCurrentUser } from '@/providers/AuthProvider.tsx';
import { ContentStatusField, initialStatus } from '@/pages/admin/ContentStatus.tsx';
import { useCmsItem, useCmsList, useCmsMutations } from '@/pages/admin/useCms.ts';
import { useHeaderTitle } from '@/stores/headerTitle.ts';

export default function TheoryEditor() {
  const { moduleId, theoryId } = useParams() as { moduleId: string; theoryId: string };
  const isNew = theoryId === 'new';
  const user = useCurrentUser();
  const navigate = useNavigate();

  const module = useCmsItem('modules', modulesApi, moduleId);
  const theories = useCmsList('theories', theoriesApi);
  const theory = useQuery({
    queryKey: queryKeys.cms.item('theories', theoryId),
    queryFn: () => theoriesApi.get(theoryId),
    enabled: !isNew,
  });
  const { create, update } = useCmsMutations(theoriesApi, { saved: 'Theorie opgeslagen.' });

  const [values, setValues] = useState({
    name: '',
    description: '',
    estimated_study_time: '' as number | '',
    sort_index: 0,
    status: 'CONCEPT' as EditableContentStatus,
  });
  const [loaded, setLoaded] = useState(isNew);
  const [positioned, setPositioned] = useState(!isNew);

  useHeaderTitle(module.data?.title ? `Module - ${module.data.title}` : null);

  // Fill the form once, while rendering: a later refetch must not overwrite what the user typed
  if (theory.data && !loaded) {
    setLoaded(true);
    setValues({
      name: theory.data.name ?? '',
      description: theory.data.description ?? '',
      estimated_study_time: theory.data.estimated_study_time ?? '',
      sort_index: theory.data.sort_index,
      status: initialStatus(theory.data.status),
    });
  }

  // New theory goes to the end of the list
  if (theories.data && !positioned) {
    setPositioned(true);
    const last = theories.data
      .filter((item) => item.module_uuid === moduleId)
      .reduce((max, item) => Math.max(max, item.sort_index + 1), 0);
    setValues((current) => ({ ...current, sort_index: last }));
  }

  const readOnly = !can(user, 'THEORIES', 'WRITE');

  const save = async () => {
    const body: TheoryInput = {
      module_uuid: moduleId,
      name: values.name.trim() || null,
      description: emptyToNull(values.description),
      estimated_study_time: values.estimated_study_time === '' ? null : values.estimated_study_time,
      sort_index: values.sort_index,
      status: values.status,
    };

    if (isNew) {
      const created = await create.mutateAsync(body);
      navigate(`/admin/modules/${moduleId}/theory/${created.uuid}`, { replace: true });
    } else {
      await update.mutateAsync({ id: theoryId, body });
    }
  };

  return (
    <PageContainer title={values.name || 'Theorie'}>
      <PageHeader
        title={isNew ? 'Theorie toevoegen' : 'Theorie bewerken'}
        actions={
          <Button component={Link} to={`/admin/modules/${moduleId}?tab=theory`} variant='secondary'>
            Ga terug
          </Button>
        }
      />
      <QueryBoundary queries={isNew ? [] : [theory]}>
        {() => (
          <Card padding='lg' className='flex flex-col gap-5'>
            <div className='grid gap-4 sm:grid-cols-[1fr_200px_160px]'>
              <TextInput
                label='Titel'
                required
                maxLength={255}
                readOnly={readOnly}
                value={values.name}
                onChange={(event) => setValues({ ...values, name: event.currentTarget.value })}
              />
              <NumberInput
                label='Leestijd (minuten)'
                min={0}
                allowDecimal={false}
                readOnly={readOnly}
                value={values.estimated_study_time}
                onChange={(value) => setValues({ ...values, estimated_study_time: typeof value === 'number' ? value : '' })}
              />
              <NumberInput
                label='Volgorde'
                min={0}
                allowDecimal={false}
                readOnly={readOnly}
                value={values.sort_index}
                onChange={(value) => setValues({ ...values, sort_index: typeof value === 'number' ? value : 0 })}
              />
            </div>
            <div>
              <p className='mb-2 text-sm font-semibold'>Inhoud</p>
              {loaded && (
                <RichTextEditor
                  label='Inhoud'
                  value={values.description}
                  onChange={(description) => setValues((current) => ({ ...current, description }))}
                  minHeight={360}
                />
              )}
            </div>
            <ContentStatusField
              readOnly={readOnly}
              value={values.status}
              onChange={(status) => setValues((current) => ({ ...current, status }))}
            />
            {!readOnly && (
              <div className='flex justify-end'>
                <Button size='lg' onClick={save} loading={create.isPending || update.isPending} disabled={!values.name.trim()}>
                  Opslaan
                </Button>
              </div>
            )}
          </Card>
        )}
      </QueryBoundary>
    </PageContainer>
  );
}
