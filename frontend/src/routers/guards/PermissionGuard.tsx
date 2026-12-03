import type { ReactNode } from 'react';
import type { PermissionAccess, PermissionResource } from '@/lib/types/api.ts';
import ScreenBlock from '@/elements/feedback/ScreenBlock.tsx';
import { can } from '@/lib/auth/permissions.ts';
import { useAuth } from '@/providers/AuthProvider.tsx';

interface PermissionGuardProps {
  resource: PermissionResource;
  access?: PermissionAccess;
  children: ReactNode;
}

export default function PermissionGuard({ resource, access = 'READ', children }: PermissionGuardProps) {
  const { user } = useAuth();

  if (!can(user, resource, access)) {
    return (
      <ScreenBlock title='Geen toegang' backTo='/admin'>
        Je hebt geen rechten om dit onderdeel te bekijken.
      </ScreenBlock>
    );
  }

  return children;
}
