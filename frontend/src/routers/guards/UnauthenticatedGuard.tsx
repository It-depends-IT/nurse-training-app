import { Navigate, Outlet, useLocation } from 'react-router';
import { useAuth } from '@/providers/AuthProvider.tsx';

export default function UnauthenticatedGuard() {
  const { user } = useAuth();
  const location = useLocation();
  const from = (location.state as { from?: string } | null)?.from;

  if (user) return <Navigate to={from ?? '/'} replace />;

  return <Outlet />;
}
