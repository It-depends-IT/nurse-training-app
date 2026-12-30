import { useEffect } from 'react';
import { Outlet } from 'react-router';
import AppHeader, { type HeaderLink } from '@/elements/layout/AppHeader.tsx';
import { brandingVariables } from '@/lib/branding.ts';
import { useAuth } from '@/providers/AuthProvider.tsx';

interface AppShellProps {
  title: string;
  subtitle: string;
  homeTo: string;
  links: HeaderLink[];
}

export default function AppShell(props: AppShellProps) {
  const branding = useAuth().user?.branding;

  // On the root element, so modals and notifications (rendered outside the shell) get the company's colours too
  useEffect(() => {
    if (!branding) return;

    const { style } = document.documentElement;
    const variables = brandingVariables(branding);
    for (const [name, value] of Object.entries(variables)) style.setProperty(name, value);

    return () => {
      for (const name of Object.keys(variables)) style.removeProperty(name);
    };
  }, [branding]);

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
