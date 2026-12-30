import { SegmentedControl } from '@mantine/core';
import type { EditableContentStatus } from '@/api/cms/resources.ts';
import type { ContentStatus } from '@/lib/types/api.ts';
import Badge from '@/elements/data/Badge.tsx';
import { CONTENT_STATUS_LABELS } from '@/lib/format/labels.ts';

/** Marks content trainees can't see yet; published content is the normal case and gets no badge. */
export function ContentStatusBadge({ status }: { status: ContentStatus }) {
  return status === 'PUBLISHED' ? null : <Badge tone='neutral'>{CONTENT_STATUS_LABELS[status]}</Badge>;
}

interface ContentStatusFieldProps {
  value: EditableContentStatus;
  onChange: (status: EditableContentStatus) => void;
  readOnly?: boolean;
}

export function ContentStatusField({ value, onChange, readOnly }: ContentStatusFieldProps) {
  return (
    <div>
      <p className='mb-1 text-sm font-semibold'>Status</p>
      <SegmentedControl
        aria-label='Status'
        readOnly={readOnly}
        data={(['CONCEPT', 'PUBLISHED'] as const).map((status) => ({
          value: status,
          label: CONTENT_STATUS_LABELS[status],
        }))}
        value={value}
        onChange={(status) => onChange(status as EditableContentStatus)}
      />
      <p className='mt-1 text-sm text-ink-secondary'>Deelnemers zien alleen wat gepubliceerd is.</p>
    </div>
  );
}

/** The status a form starts with; new content is a draft. */
export function initialStatus(status: ContentStatus | undefined): EditableContentStatus {
  return status === 'PUBLISHED' ? 'PUBLISHED' : 'CONCEPT';
}
