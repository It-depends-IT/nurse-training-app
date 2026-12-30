import { lazy, Suspense } from 'react';
import { Route, Routes } from 'react-router';
import Spinner from '@/elements/feedback/Spinner.tsx';
import AppShell from '@/elements/layout/AppShell.tsx';
import { can, canAdministrate } from '@/lib/auth/permissions.ts';
import { AuthProvider, useAuth } from '@/providers/AuthProvider.tsx';
import AdminGuard from '@/routers/guards/AdminGuard.tsx';
import AuthenticatedGuard from '@/routers/guards/AuthenticatedGuard.tsx';
import UnauthenticatedGuard from '@/routers/guards/UnauthenticatedGuard.tsx';
import { routerImports } from '@/routers/routerImports.ts';

const AuthenticationRouter = lazy(routerImports.authentication);
const CoursesRouter = lazy(routerImports.courses);
const AdminRouter = lazy(routerImports.admin);
const ResetPassword = lazy(() => import('@/pages/auth/ResetPassword.tsx'));
const VerifyEmail = lazy(() => import('@/pages/auth/VerifyEmail.tsx'));

function TraineeShell() {
  const { user } = useAuth();

  return (
    <AppShell
      title='Kraamafdeling Oefenen'
      subtitle='Oefenen'
      homeTo='/'
      links={[
        { to: '/', label: 'Modules', end: true, match: ['/modules'] },
        { to: '/certificates', label: 'Certificaten' },
        { to: '/account', label: 'Mijn account' },
        ...(canAdministrate(user) ? [{ to: '/admin', label: 'Administratie' }] : []),
      ]}
    />
  );
}

function AdminShell() {
  const { user } = useAuth();

  return (
    <AppShell
      title='Kraamafdeling Oefenen'
      subtitle='Administratie'
      homeTo='/admin'
      links={[
        { to: '/admin', label: 'Dashboard', end: true },
        { to: '/admin/modules', label: 'Modules' },
        { to: '/admin/accounts', label: 'Accounts' },
        { to: '/admin/organisation', label: 'Organisatie' },
        ...(can(user, 'AUDIT_LOGS') ? [{ to: '/admin/audit-logs', label: 'Logboek' }] : []),
        { to: '/', label: 'Oefenen', end: true },
      ]}
    />
  );
}

export default function RouterRoutes() {
  return (
    <AuthProvider>
      <Suspense fallback={<Spinner.Centered />}>
        <Routes>
          {/* Links from emails work whether or not someone is logged in */}
          <Route path='/reset-password' element={<ResetPassword />} />
          <Route path='/verify-email' element={<VerifyEmail />} />

          <Route element={<UnauthenticatedGuard />}>
            <Route path='/login' element={<AuthenticationRouter />} />
            <Route path='/register' element={<AuthenticationRouter />} />
            <Route path='/forgot-password' element={<AuthenticationRouter />} />
          </Route>

          <Route element={<AuthenticatedGuard />}>
            <Route element={<AdminGuard />}>
              <Route element={<AdminShell />}>
                <Route path='/admin/*' element={<AdminRouter />} />
              </Route>
            </Route>

            <Route element={<TraineeShell />}>
              <Route path='/*' element={<CoursesRouter />} />
            </Route>
          </Route>
        </Routes>
      </Suspense>
    </AuthProvider>
  );
}
