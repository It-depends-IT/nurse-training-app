import { useMutation, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import type { ModuleCertificate } from '@/lib/types/api.ts';
import { downloadCertificate, getCertificates } from '@/api/courses/courses.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import Badge from '@/elements/data/Badge.tsx';
import EmptyState from '@/elements/feedback/EmptyState.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import { formatDate } from '@/lib/format/date.ts';
import { notify } from '@/lib/notify.ts';
import { queryKeys } from '@/lib/queryKeys.ts';

export default function Certificates() {
  const certificates = useQuery({
    queryKey: queryKeys.courses.certificates,
    queryFn: getCertificates,
    // The PDF is generated in the background, usually within seconds
    refetchInterval: (query) => (query.state.data?.some((certificate) => !certificate.asset_uuid) ? 5000 : false),
  });

  return (
    <PageContainer title='Certificaten'>
      <PageHeader
        title='Certificaten'
        description='Je ontvangt een certificaat wanneer je alle casussen van een module met certificaat hebt afgerond.'
      />
      <QueryBoundary queries={[certificates]}>
        {() =>
          certificates.data!.length === 0 ? (
            <EmptyState title='Nog geen certificaten'>Rond alle casussen van een module af om er een te ontvangen.</EmptyState>
          ) : (
            <div className='flex flex-col gap-3'>
              {certificates.data!.map((certificate) => (
                <CertificateCard key={certificate.uuid} certificate={certificate} />
              ))}
            </div>
          )
        }
      </QueryBoundary>
    </PageContainer>
  );
}

function CertificateCard({ certificate }: { certificate: ModuleCertificate }) {
  const download = useMutation({
    mutationFn: () => downloadCertificate(certificate.uuid),
    onSuccess: (blob) => {
      const url = URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = `certificaat-${(certificate.module?.title ?? 'module').toLowerCase().replaceAll(/\s+/g, '-')}.pdf`;
      link.click();
      URL.revokeObjectURL(url);
    },
    onError: notify.apiError,
  });

  const [now] = useState(() => Date.now());
  const expired = !!certificate.expires_at && new Date(certificate.expires_at).getTime() <= now;

  return (
    <Card radius='m' className='flex flex-wrap items-center justify-between gap-4'>
      <div>
        <div className='flex flex-wrap items-center gap-3'>
          <h2 className='text-lg font-semibold'>{certificate.module?.title ?? 'Module'}</h2>
          {expired && <Badge tone='danger'>Verlopen</Badge>}
        </div>
        <p className='text-sm text-ink-secondary'>
          Uitgereikt op {formatDate(certificate.issued_at)}
          {certificate.expires_at && ` · ${expired ? 'verlopen op' : 'geldig tot'} ${formatDate(certificate.expires_at)}`}
        </p>
        {expired && (
          <p className='text-sm text-ink-secondary'>
            {certificate.renewed_at
              ? `Vernieuwd op ${formatDate(certificate.renewed_at)}.`
              : 'Rond alle casussen van de module opnieuw af voor een nieuw certificaat.'}
          </p>
        )}
      </div>
      <Button onClick={() => download.mutate()} loading={download.isPending} disabled={!certificate.asset_uuid}>
        {certificate.asset_uuid ? 'Download PDF' : 'Wordt aangemaakt…'}
      </Button>
    </Card>
  );
}
