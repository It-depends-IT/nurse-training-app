import { Modal } from '@mantine/core';
import { useQuery } from '@tanstack/react-query';
import { getTerms } from '@/api/courses/courses.ts';
import EmptyState from '@/elements/feedback/EmptyState.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import RichText from '@/elements/richText/RichText.tsx';
import { queryKeys } from '@/lib/queryKeys.ts';

interface TermsModalProps {
  moduleId: string;
  caseId: string;
  opened: boolean;
  onClose: () => void;
}

/** The glossary ("Begrippenlijst") of a case. Closing it returns to where the user was. */
export default function TermsModal({ moduleId, caseId, opened, onClose }: TermsModalProps) {
  const terms = useQuery({
    queryKey: queryKeys.courses.terms(moduleId, caseId),
    queryFn: () => getTerms(moduleId, caseId),
    enabled: opened,
  });

  return (
    <Modal opened={opened} onClose={onClose} title='Begrippenlijst' size='lg'>
      <QueryBoundary queries={[terms]}>
        {() =>
          terms.data!.length === 0 ? (
            <EmptyState title='Deze casus heeft geen begrippen' />
          ) : (
            <dl className='flex flex-col gap-4'>
              {terms.data!.map((term) => (
                <div key={term.uuid} className='border-b border-line-subtle pb-4 last:border-none'>
                  <dt className='text-lg font-semibold'>{term.term}</dt>
                  <dd className='mt-1 text-ink-secondary'>
                    <RichText value={term.description} />
                  </dd>
                </div>
              ))}
            </dl>
          )
        }
      </QueryBoundary>
    </Modal>
  );
}
