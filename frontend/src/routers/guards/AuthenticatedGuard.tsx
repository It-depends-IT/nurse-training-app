import { Navigate, Outlet, useLocation } from 'react-router';
import { useAuth } from '@/providers/AuthProvider.tsx';

export default function AuthenticatedGuard() {
  const { user } = useAuth();
  const location = useLocation();

  if (!user) {
    return <Navigate to='/login' replace state={{ from: location.pathname + location.search }} />;
  }

  return <Outlet />;
}
