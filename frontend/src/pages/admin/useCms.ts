import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { CrudApi } from '@/api/cms/crud.ts';
import { notify } from '@/lib/notify.ts';
import { queryKeys } from '@/lib/queryKeys.ts';

/** Lists a CMS resource. The CMS has no filters, so pages filter the (company-scoped) list themselves. */
export function useCmsList<T>(resource: string, api: Pick<CrudApi<T, never>, 'list'>, enabled = true) {
  return useQuery({ queryKey: queryKeys.cms.list(resource), queryFn: api.list, enabled });
}

export function useCmsItem<T>(resource: string, api: Pick<CrudApi<T, never>, 'get'>, id: string) {
  return useQuery({ queryKey: queryKeys.cms.item(resource, id), queryFn: () => api.get(id) });
}

/**
 * Create, update and delete for one resource. Every change refreshes all CMS lists: a change can affect other
 * resources (deleting a question clears the options that pointed to it).
 */
export function useCmsMutations<T, Input>(api: CrudApi<T, Input>, messages: { saved?: string; removed?: string } = {}) {
  const queryClient = useQueryClient();
  const onSettled = () => queryClient.invalidateQueries({ queryKey: queryKeys.cms.all });

  const create = useMutation({
    mutationFn: (body: Input) => api.create(body),
    onSuccess: () => messages.saved && notify.success(messages.saved),
    onError: notify.apiError,
    onSettled,
  });

  const update = useMutation({
    mutationFn: ({ id, body }: { id: string; body: Input }) => api.update(id, body),
    onSuccess: () => messages.saved && notify.success(messages.saved),
    onError: notify.apiError,
    onSettled,
  });

  const remove = useMutation({
    mutationFn: (id: string) => api.remove(id),
    onSuccess: () => messages.removed && notify.success(messages.removed),
    onError: notify.apiError,
    onSettled,
  });

  return { create, update, remove };
}

export function bySortIndex<T extends { sort_index: number }>(a: T, b: T) {
  return a.sort_index - b.sort_index;
}

export function matches(search: string, ...values: (string | null | undefined)[]) {
  const needle = search.trim().toLowerCase();
  return !needle || values.some((value) => value?.toLowerCase().includes(needle));
}
