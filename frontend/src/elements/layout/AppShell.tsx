import { Outlet } from 'react-router';
import AppHeader, { type HeaderLink } from '@/elements/layout/AppHeader.tsx';

interface AppShellProps {
  title: string;
  subtitle: string;
  homeTo: string;
  links: HeaderLink[];
}

export default function AppShell(props: AppShellProps) {
  return (
    <div className='flex min-h-screen flex-col'>
      <a href='#main' className='sr-only focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-[200] focus:bg-card focus:p-2'>
        Naar de inhoud
      </a>
      <AppHeader {...props} />
      <Outlet />
    </div>
  );
}
