import { Outlet } from 'react-router';
import ScreenBlock from '@/elements/feedback/ScreenBlock.tsx';
import { canAdministrate } from '@/lib/auth/permissions.ts';
import { useAuth } from '@/providers/AuthProvider.tsx';

export default function AdminGuard() {
  const { user } = useAuth();

  if (!canAdministrate(user)) {
    return (
      <ScreenBlock title='Geen toegang' backTo='/'>
        Je hebt geen rechten voor de administratie.
      </ScreenBlock>
    );
  }

  return <Outlet />;
}
