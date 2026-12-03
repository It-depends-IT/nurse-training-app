import type { ReactNode } from 'react';
import { Link } from 'react-router';
import Button from '@/elements/buttons/Button.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';

interface ScreenBlockProps {
  title: string;
  children: ReactNode;
  backTo?: string;
}

/** Full page message, e.g. for "not found" and "no access". */
export default function ScreenBlock({ title, children, backTo }: ScreenBlockProps) {
  return (
    <PageContainer title={title}>
      <div className='mx-auto flex max-w-lg flex-col items-center gap-4 py-16 text-center'>
        <h1 className='text-[2rem] leading-10 font-bold'>{title}</h1>
        <div className='text-ink-secondary'>{children}</div>
        {backTo && (
          <Button component={Link} to={backTo} variant='secondary'>
            Terug naar overzicht
          </Button>
        )}
      </div>
    </PageContainer>
  );
}
