import type { ReactNode } from 'react';
import { Route, Routes } from 'react-router';
import type { PermissionResource } from '@/lib/types/api.ts';
import ScreenBlock from '@/elements/feedback/ScreenBlock.tsx';
import AccountProfile from '@/pages/admin/accounts/AccountProfile.tsx';
import AccountsList from '@/pages/admin/accounts/AccountsList.tsx';
import AdminDashboard from '@/pages/admin/AdminDashboard.tsx';
import AuditLogs from '@/pages/admin/auditLogs/AuditLogs.tsx';
import CaseEditor from '@/pages/admin/cases/CaseEditor.tsx';
import ModuleDetail from '@/pages/admin/modules/ModuleDetail.tsx';
import ModulesList from '@/pages/admin/modules/ModulesList.tsx';
import TheoryEditor from '@/pages/admin/modules/TheoryEditor.tsx';
import Organisation from '@/pages/admin/organisation/Organisation.tsx';
import PermissionGuard from '@/routers/guards/PermissionGuard.tsx';

interface AdminRoute {
  path: string;
  element: ReactNode;
  /** Read access needed to open the page; the page hides what the user can't change. */
  resource?: PermissionResource;
}

const adminRoutes: AdminRoute[] = [
  { path: '', element: <AdminDashboard /> },
  { path: 'modules', element: <ModulesList />, resource: 'MODULES' },
  { path: 'modules/:moduleId', element: <ModuleDetail />, resource: 'CASES' },
  { path: 'modules/:moduleId/cases/:caseId', element: <CaseEditor />, resource: 'QUESTIONS' },
  { path: 'modules/:moduleId/theory/:theoryId', element: <TheoryEditor />, resource: 'THEORIES' },
  { path: 'accounts', element: <AccountsList />, resource: 'USERS' },
  { path: 'accounts/:userId', element: <AccountProfile />, resource: 'USERS' },
  { path: 'organisation', element: <Organisation /> },
  { path: 'audit-logs', element: <AuditLogs />, resource: 'AUDIT_LOGS' },
];

export default function AdminRouter() {
  return (
    <Routes>
      {adminRoutes.map(({ path, element, resource }) => (
        <Route
          key={path}
          path={path}
          element={resource ? <PermissionGuard resource={resource}>{element}</PermissionGuard> : element}
        />
      ))}
      <Route
        path='*'
        element={
          <ScreenBlock title='Pagina niet gevonden' backTo='/admin'>
            Deze pagina bestaat niet (meer).
          </ScreenBlock>
        }
      />
    </Routes>
  );
}
