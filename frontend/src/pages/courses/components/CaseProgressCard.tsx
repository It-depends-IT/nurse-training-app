import { Link } from 'react-router';
import type { CaseWithProgress } from '@/lib/types/api.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import Badge from '@/elements/data/Badge.tsx';
import { ProgressStatus } from '@/elements/data/StatusLabel.tsx';
import { CASE_STATUS_LABELS, CASE_TYPE_LABELS, isInProgress, progressGroup, studyTime } from '@/lib/format/labels.ts';
import { toPlainText } from '@/lib/richText.ts';

const TONE = { not_started: 'neutral', started: 'warning', completed: 'success' } as const;

export default function CaseProgressCard({ item }: { item: CaseWithProgress }) {
  const group = progressGroup(item.progress.status);
  const time = studyTime(item.estimated_study_time);
  const base = `/modules/${item.module_uuid}/cases/${item.uuid}`;
  const inProgress = isInProgress(item.progress);

  return (
    <Card tone={TONE[group]} radius='m' className='flex flex-wrap items-center justify-between gap-4'>
      <div className='flex min-w-0 flex-col gap-2'>
        <div className='flex flex-wrap items-center gap-3'>
          <h3 className='text-lg font-semibold'>{item.name ?? 'Naamloze casus'}</h3>
          <Badge>{CASE_TYPE_LABELS[item.type]}</Badge>
        </div>
        {item.description && <p className='line-clamp-2 text-sm text-ink-secondary'>{toPlainText(item.description)}</p>}
        <div className='flex flex-wrap items-center gap-4 text-sm text-ink-secondary'>
          <ProgressStatus group={group} label={CASE_STATUS_LABELS[item.progress.status]} />
          {time && <span>Geschatte tijd: {time}</span>}
        </div>
      </div>
      <Button component={Link} to={inProgress ? `${base}/play` : base} variant={inProgress ? 'primary' : 'secondary'}>
        {inProgress ? 'Hervatten' : item.progress.status === 'FAILED' ? 'Opnieuw proberen' : 'Bekijk casus'}
      </Button>
    </Card>
  );
}
