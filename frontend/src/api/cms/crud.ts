import { axiosInstance } from '@/api/axios.ts';

export interface CrudApi<T, Input> {
  list: () => Promise<T[]>;
  get: (id: string) => Promise<T>;
  create: (body: Input) => Promise<T>;
  update: (id: string, body: Input) => Promise<T>;
  remove: (id: string) => Promise<void>;
}

/**
 * Every flat CMS resource has the same five operations (`GetX`, `GetXs`, `PostX`, `UpdateX`, `DeleteX`)
 * under `/api/cms/<resource>`. The backend scopes all of them to the user's company.
 */
export function crudApi<T, Input>(resource: string): CrudApi<T, Input> {
  const base = `/api/cms/${resource}`;

  return {
    list: async () => (await axiosInstance.get<T[] | null>(base)).data ?? [],
    get: async (id) => (await axiosInstance.get<T>(`${base}/${id}`)).data,
    create: async (body) => (await axiosInstance.post<T>(base, body)).data,
    update: async (id, body) => (await axiosInstance.put<T>(`${base}/${id}`, body)).data,
    remove: async (id) => {
      await axiosInstance.delete(`${base}/${id}`);
    },
  };
}
