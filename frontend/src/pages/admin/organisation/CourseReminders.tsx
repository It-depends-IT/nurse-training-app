import { NumberInput, Select, Switch } from '@mantine/core';
import { useForm } from '@mantine/form';
import type { CourseReminderSetting } from '@/lib/types/api.ts';
import { reminderSettingsApi } from '@/api/cms/resources.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import { can } from '@/lib/auth/permissions.ts';
import { useCmsList, useCmsMutations } from '@/pages/admin/useCms.ts';
import { useCurrentUser } from '@/providers/AuthProvider.tsx';

const HOURS = Array.from({ length: 24 }, (_, hour) => ({
  value: String(hour),
  label: `${String(hour).padStart(2, '0')}:00`,
}));

function between(min: number, max: number) {
  return (value: number | string) =>
    typeof value === 'number' && value >= min && value <= max ? null : `Vul een getal van ${min} tot ${max} in.`;
}

/** "Herinneringen": emails to trainees who haven't made progress for a while. */
export default function CourseReminders() {
  const user = useCurrentUser();
  const settings = useCmsList('course-reminder-settings', reminderSettingsApi);

  return (
    <QueryBoundary queries={[settings]}>
      {() => {
        const setting = settings.data!.find((item) => item.company_uuid === user.company_uuid);
        return <ReminderForm key={setting?.uuid ?? 'new'} setting={setting} />;
      }}
    </QueryBoundary>
  );
}

function ReminderForm({ setting }: { setting: CourseReminderSetting | undefined }) {
  const user = useCurrentUser();
  const { create, update } = useCmsMutations(reminderSettingsApi, { saved: 'Herinneringen opgeslagen.' });
  const readOnly = !can(user, 'COURSE_REMINDERS', 'WRITE');

  const form = useForm({
    mode: 'controlled',
    initialValues: {
      enabled: setting?.enabled ?? false,
      send_hour: String(setting?.send_hour ?? 9),
      inactivity_days: setting?.inactivity_days ?? 7,
      interval_days: setting?.interval_days ?? 7,
      max_reminders: setting?.max_reminders ?? 3,
    },
    validate: {
      inactivity_days: between(1, 365),
      interval_days: between(1, 365),
      max_reminders: between(1, 100),
    },
  });

  const submit = form.onSubmit(async (values) => {
    const body = { ...values, company_uuid: user.company_uuid, send_hour: Number(values.send_hour) };
    if (setting) await update.mutateAsync({ id: setting.uuid, body });
    else await create.mutateAsync(body);
  });

  return (
    <Card padding='lg' className='max-w-3xl'>
      <form onSubmit={submit} className='flex flex-col gap-5'>
        <div>
          <h2 className='text-xl font-semibold'>Herinneringen</h2>
          <p className='text-sm text-ink-secondary'>
            Stuur deelnemers met een onafgeronde module een e-mail wanneer ze een tijd niet hebben geoefend.
          </p>
        </div>
        <Switch
          label='Herinneringen versturen'
          disabled={readOnly}
          {...form.getInputProps('enabled', { type: 'checkbox' })}
        />
        <div className='grid gap-4 sm:grid-cols-2'>
          <NumberInput
            label='Dagen zonder voortgang'
            description='Daarna volgt de eerste herinnering.'
            min={1}
            max={365}
            allowDecimal={false}
            readOnly={readOnly}
            {...form.getInputProps('inactivity_days')}
          />
          <NumberInput
            label='Dagen tussen herinneringen'
            description='Aan dezelfde deelnemer.'
            min={1}
            max={365}
            allowDecimal={false}
            readOnly={readOnly}
            {...form.getInputProps('interval_days')}
          />
          <NumberInput
            label='Maximaal aantal herinneringen'
            description='Totdat de deelnemer weer voortgang maakt.'
            min={1}
            max={100}
            allowDecimal={false}
            readOnly={readOnly}
            {...form.getInputProps('max_reminders')}
          />
          <Select
            label='Versturen vanaf'
            description='Nederlandse tijd.'
            allowDeselect={false}
            data={HOURS}
            readOnly={readOnly}
            {...form.getInputProps('send_hour')}
          />
        </div>
        {!readOnly && (
          <div className='flex justify-end'>
            <Button type='submit' loading={create.isPending || update.isPending}>
              Opslaan
            </Button>
          </div>
        )}
      </form>
    </Card>
  );
}
