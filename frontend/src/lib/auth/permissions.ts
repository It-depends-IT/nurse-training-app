import type { CurrentUser, PermissionAccess, PermissionResource } from '@/lib/types/api.ts';

export function isAdmin(user: CurrentUser | null | undefined) {
  return !!user && (!!user.general_admin || !!user.company_admin);
}

/**
 * Mirrors `rbac.Permissions.Can` in the backend: admins can do everything (in their company), other users need
 * the resource in one of their roles. Write access includes read access.
 */
export function can(user: CurrentUser | null | undefined, resource: PermissionResource, access: PermissionAccess = 'READ') {
  if (!user) return false;
  if (isAdmin(user)) return true;

  return (user.permissions ?? []).some(
    (permission) => permission.resource === resource && (access === 'READ' || permission.access === 'WRITE'),
  );
}

/** Whether the user may open the administration at all. */
export function canAdministrate(user: CurrentUser | null | undefined) {
  return isAdmin(user) || (user?.permissions?.length ?? 0) > 0;
}
