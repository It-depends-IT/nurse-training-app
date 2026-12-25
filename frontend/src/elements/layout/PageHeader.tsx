import type { ReactNode } from 'react';

interface PageHeaderProps {
  title: ReactNode;
  description?: ReactNode;
  /** Shown on the right, e.g. "Ga terug" or a search field. */
  actions?: ReactNode;
}

export default function PageHeader({ title, description, actions }: PageHeaderProps) {
  return (
    <div className='mb-6 flex flex-wrap items-start justify-between gap-4'>
      <div className='min-w-0'>
        <h1 className='text-[2rem] leading-10 font-bold break-words'>{title}</h1>
        {description && <div className='mt-2 text-ink-secondary'>{description}</div>}
      </div>
      {actions && <div className='flex flex-wrap items-center gap-3'>{actions}</div>}
    </div>
  );
}
