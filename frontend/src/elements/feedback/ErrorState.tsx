import { IconAlertTriangle } from '@tabler/icons-react';
import { httpErrorToHuman } from '@/api/axios.ts';
import Button from '@/elements/buttons/Button.tsx';

interface ErrorStateProps {
  error: unknown;
  title?: string;
  onRetry?: () => void;
}

export default function ErrorState({ error, title = 'Er ging iets mis', onRetry }: ErrorStateProps) {
  return (
    <div role='alert' className='mx-auto flex max-w-lg flex-col items-center gap-3 px-6 py-16 text-center'>
      <IconAlertTriangle size={40} className='text-danger' aria-hidden />
      <h2 className='text-xl font-semibold'>{title}</h2>
      <p className='text-ink-secondary'>{httpErrorToHuman(error)}</p>
      {onRetry && (
        <Button variant='secondary' onClick={onRetry}>
          Opnieuw proberen
        </Button>
      )}
    </div>
  );
}
