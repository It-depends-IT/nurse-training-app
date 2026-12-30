import UmcgLogo from '@/elements/layout/UmcgLogo.tsx';
import { useAuth } from '@/providers/AuthProvider.tsx';

/** The logo of the user's company, or the UMCG wordmark of the design when it has none. */
export default function CompanyLogo() {
  const { user } = useAuth();
  const url = user?.branding?.logo_url;
  if (!url) return <UmcgLogo />;

  return (
    <img
      src={url}
      alt={user?.company?.name ?? 'Logo'}
      className='h-[36px] max-w-[130px] shrink-0 object-contain object-left'
    />
  );
}
