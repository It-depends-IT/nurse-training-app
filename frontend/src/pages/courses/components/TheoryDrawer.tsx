import { Accordion, Drawer } from '@mantine/core';
import { useQuery } from '@tanstack/react-query';
import { getTheories } from '@/api/courses/courses.ts';
import EmptyState from '@/elements/feedback/EmptyState.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import RichText from '@/elements/richText/RichText.tsx';
import { queryKeys } from '@/lib/queryKeys.ts';

interface TheoryDrawerProps {
  moduleId: string;
  opened: boolean;
  onClose: () => void;
}

/** The theory of the module, to look something up during a case without leaving it. */
export default function TheoryDrawer({ moduleId, opened, onClose }: TheoryDrawerProps) {
  const theories = useQuery({
    queryKey: queryKeys.courses.theories(moduleId),
    queryFn: () => getTheories(moduleId),
    enabled: opened,
  });

  return (
    <Drawer opened={opened} onClose={onClose} title='Theorie' position='right' size='lg'>
      <QueryBoundary queries={[theories]}>
        {() =>
          theories.data!.length === 0 ? (
            <EmptyState title='Deze module heeft geen theorie' />
          ) : (
            <Accordion variant='separated' radius='md'>
              {theories.data!.map((theory) => (
                <Accordion.Item key={theory.uuid} value={theory.uuid}>
                  <Accordion.Control>{theory.name ?? 'Naamloos'}</Accordion.Control>
                  <Accordion.Panel>
                    <RichText value={theory.description} />
                  </Accordion.Panel>
                </Accordion.Item>
              ))}
            </Accordion>
          )
        }
      </QueryBoundary>
    </Drawer>
  );
}
