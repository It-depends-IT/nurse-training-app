import type { Asset } from '@/lib/types/api.ts';
import { axiosInstance } from '@/api/axios.ts';

export const ASSET_TYPES = 'image/png,image/jpeg,image/gif,image/webp';
export const MAX_ASSET_SIZE = 10 * 1024 * 1024;

export async function uploadAsset(companyId: string, collection: string, file: File) {
  const body = new FormData();
  body.append('file', file);
  body.append('company_uuid', companyId);
  body.append('collection', collection);

  // Overrides the JSON default of the instance; the browser adds the boundary
  const { data } = await axiosInstance.post<Asset>('/api/cms/assets', body, {
    headers: { 'Content-Type': 'multipart/form-data' },
  });
  return data;
}
