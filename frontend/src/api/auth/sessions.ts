import type { Session } from '@/lib/types/api.ts';
import { axiosInstance } from '@/api/axios.ts';

export async function getSessions() {
  const { data } = await axiosInstance.get<Session[] | null>('/api/auth/sessions');
  return data ?? [];
}

export async function deleteSession(id: string) {
  await axiosInstance.delete(`/api/auth/sessions/${id}`);
}
