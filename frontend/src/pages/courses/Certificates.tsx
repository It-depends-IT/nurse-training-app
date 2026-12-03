import { useMutation, useQuery } from '@tanstack/react-query';
import type { ModuleCertificate } from '@/lib/types/api.ts';
import { downloadCertificate, getCertificates } from '@/api/courses/courses.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import EmptyState from '@/elements/feedback/EmptyState.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import { formatDate } from '@/lib/format/date.ts';
import { notify } from '@/lib/notify.ts';
import { queryKeys } from '@/lib/queryKeys.ts';

export default function Certificates() {
  const certificates = useQuery({ queryKey: queryKeys.courses.certificates, queryFn: getCertificates });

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

  return (
    <Card radius='m' className='flex flex-wrap items-center justify-between gap-4'>
      <div>
        <h2 className='text-lg font-semibold'>{certificate.module?.title ?? 'Module'}</h2>
        <p className='text-sm text-ink-secondary'>Uitgereikt op {formatDate(certificate.issued_at)}</p>
      </div>
      <Button onClick={() => download.mutate()} loading={download.isPending}>
        Download PDF
      </Button>
    </Card>
  );
}
