import { useLocation } from 'react-router';
import ForgotPassword from '@/pages/auth/ForgotPassword.tsx';
import Login from '@/pages/auth/Login.tsx';
import Register from '@/pages/auth/Register.tsx';

/** Routes for visitors who are not logged in. */
export default function AuthenticationRouter() {
  const { pathname } = useLocation();

  switch (pathname) {
    case '/register':
      return <Register />;
    case '/forgot-password':
      return <ForgotPassword />;
    default:
      return <Login />;
  }
}
