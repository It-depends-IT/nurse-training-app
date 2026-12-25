import type { ReactNode } from 'react';
import ErrorState from '@/elements/feedback/ErrorState.tsx';
import Spinner from '@/elements/feedback/Spinner.tsx';

interface QueryLike {
  isPending: boolean;
  isError: boolean;
  error: unknown;
  refetch: () => unknown;
}

/** Shows a spinner while any of the queries loads and an error state when one of them failed. */
export default function QueryBoundary({ queries, children }: { queries: QueryLike[]; children: () => ReactNode }) {
  const failed = queries.find((query) => query.isError);
  if (failed) return <ErrorState error={failed.error} onRetry={() => queries.forEach((query) => query.refetch())} />;
  if (queries.some((query) => query.isPending)) return <Spinner.Centered />;

  return children();
}
