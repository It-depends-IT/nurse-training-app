import type { ProgressGroup } from '@/lib/format/labels.ts';
import checkCircleIcon from '@/assets/icons/check-circle.svg';
import completedIcon from '@/assets/icons/completed.svg';
import notStartedIcon from '@/assets/icons/not-started.svg';
import startedIcon from '@/assets/icons/started.svg';

const PROGRESS = {
  not_started: { icon: notStartedIcon, className: 'text-neutral-status', label: 'Nog niet gestart' },
  started: { icon: startedIcon, className: 'text-warning', label: 'Gestart' },
  completed: { icon: completedIcon, className: 'text-success', label: 'Afgerond' },
} satisfies Record<ProgressGroup, { icon: string; className: string; label: string }>;

export const PROGRESS_LABELS: Record<ProgressGroup, string> = {
  not_started: PROGRESS.not_started.label,
  started: PROGRESS.started.label,
  completed: PROGRESS.completed.label,
};

export const PROGRESS_ICONS: Record<ProgressGroup, string> = {
  not_started: notStartedIcon,
  started: startedIcon,
  completed: completedIcon,
};

/** Icon and coloured text for case progress, as on the account page of the design. */
export function ProgressStatus({ group, label }: { group: ProgressGroup; label?: string }) {
  const status = PROGRESS[group];

  return (
    <span className={`inline-flex items-center gap-[5px] text-sm ${status.className}`}>
      <img src={status.icon} alt='' width={16} height={16} />
      {label ?? status.label}
    </span>
  );
}

/** Green check with "Actief" or a red cross with "Inactief", as on the accounts page. */
export function AccountStatus({ active, label }: { active: boolean; label: string }) {
  return (
    <span className={`inline-flex items-center gap-[5px] text-sm ${active ? 'text-success' : 'text-danger'}`}>
      {active ? (
        <img src={checkCircleIcon} alt='' width={16} height={16} />
      ) : (
        <svg width='16' height='16' viewBox='0 0 18.8 18.8' fill='none' aria-hidden>
          <path
            d='M17.9 9.4C17.9 14.0944 14.0944 17.9 9.4 17.9C4.70558 17.9 0.9 14.0944 0.9 9.4C0.9 4.70558 4.70558 0.9 9.4 0.9C14.0944 0.9 17.9 4.70558 17.9 9.4Z'
            stroke='currentColor'
            strokeWidth='1.8'
          />
          <path d='M6.4 6.4L12.4 12.4M12.4 6.4L6.4 12.4' stroke='currentColor' strokeWidth='1.8' strokeLinecap='round' />
        </svg>
      )}
      {label}
    </span>
  );
}
