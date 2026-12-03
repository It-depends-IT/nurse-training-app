import { useQuery } from '@tanstack/react-query';
import { Link, useParams } from 'react-router';
import { getModule, getTheory } from '@/api/courses/courses.ts';
import Button from '@/elements/buttons/Button.tsx';
import Card from '@/elements/cards/Card.tsx';
import QueryBoundary from '@/elements/feedback/QueryBoundary.tsx';
import PageContainer from '@/elements/layout/PageContainer.tsx';
import PageHeader from '@/elements/layout/PageHeader.tsx';
import RichText from '@/elements/richText/RichText.tsx';
import { studyTime } from '@/lib/format/labels.ts';
import { queryKeys } from '@/lib/queryKeys.ts';
import { useHeaderTitle } from '@/stores/headerTitle.ts';

export default function TheoryPage() {
  const { moduleId, theoryId } = useParams() as { moduleId: string; theoryId: string };
  const module = useQuery({ queryKey: queryKeys.courses.module(moduleId), queryFn: () => getModule(moduleId) });
  const theory = useQuery({
    queryKey: queryKeys.courses.theory(moduleId, theoryId),
    queryFn: () => getTheory(moduleId, theoryId),
  });

  useHeaderTitle(module.data?.title ? `Module - ${module.data.title}` : null);

  return (
    <PageContainer title={theory.data?.name ?? 'Theorie'}>
      <QueryBoundary queries={[theory]}>
        {() => (
          <>
            <PageHeader
              title={theory.data!.name ?? 'Theorie'}
              description={
                studyTime(theory.data!.estimated_study_time) && `Leestijd: ${studyTime(theory.data!.estimated_study_time)}`
              }
              actions={
                <Button component={Link} to={`/modules/${moduleId}?tab=theory`} size='lg'>
                  Ga terug
                </Button>
              }
            />
            <Card padding='lg' className='max-w-3xl'>
              <RichText value={theory.data!.description} />
            </Card>
          </>
        )}
      </QueryBoundary>
    </PageContainer>
  );
}
