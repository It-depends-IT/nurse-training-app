import classes from './StepPagination.module.css';

interface StepPaginationProps {
  /** Number of steps; the current step is zero-based. */
  total: number;
  current: number;
  onChange: (step: number) => void;
  label?: string;
}

/** "Vorige · 1 · 2 · … · Volgende": shows the current step with its neighbours. */
export default function StepPagination({ total, current, onChange, label = 'Stappen' }: StepPaginationProps) {
  if (total <= 1) return null;

  const visible = [current - 1, current, current + 1].filter((step) => step >= 0 && step < total);
  const lastVisible = visible[visible.length - 1];

  return (
    <nav aria-label={label} className='flex flex-wrap items-center justify-center gap-2'>
      <button type='button' className={classes.page} disabled={current === 0} onClick={() => onChange(current - 1)}>
        Vorige
      </button>
      {visible[0] > 0 && <span className={classes.gap}>…</span>}
      {visible.map((step) => (
        <button
          key={step}
          type='button'
          className={classes.page}
          aria-current={step === current ? 'step' : undefined}
          onClick={() => onChange(step)}
        >
          {step + 1}
        </button>
      ))}
      {lastVisible < total - 1 && <span className={classes.gap}>…</span>}
      <button
        type='button'
        className={classes.page}
        disabled={current >= total - 1}
        onClick={() => onChange(current + 1)}
      >
        Volgende
      </button>
    </nav>
  );
}
