import type { ReactNode } from 'react';

export default function EmptyState({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className='rounded-[var(--radius-l)] border border-dashed border-line bg-card px-6 py-10 text-center'>
      <p className='font-semibold'>{title}</p>
      {children && <div className='mt-2 text-sm text-ink-secondary'>{children}</div>}
    </div>
  );
}
