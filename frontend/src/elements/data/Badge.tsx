import type { ReactNode } from 'react';

type BadgeTone = 'warning' | 'success' | 'neutral' | 'danger';

const TONES: Record<BadgeTone, string> = {
  warning: 'bg-warning-soft text-warning-text',
  success: 'bg-[#e8f3e7] text-success',
  neutral: 'bg-line-subtle text-ink-secondary',
  danger: 'bg-[#fdecec] text-danger',
};

/** The rounded "Badge / Verplicht" of the design. */
export default function Badge({ tone = 'warning', children }: { tone?: BadgeTone; children: ReactNode }) {
  return (
    <span className={`inline-flex items-center rounded-full px-[10px] py-[3px] text-sm font-semibold ${TONES[tone]}`}>
      {children}
    </span>
  );
}
