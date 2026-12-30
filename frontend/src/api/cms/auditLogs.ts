import type { AuditAction, AuditLog } from '@/lib/types/api.ts';
import { axiosInstance } from '@/api/axios.ts';

export interface AuditLogFilters {
  action?: AuditAction;
  resource?: string;
  /** ISO timestamps; `to` is exclusive. */
  from?: string;
  to?: string;
}

export const AUDIT_LOG_PAGE_SIZE = 50;

/** One page, newest first. `before` is the uuid of the last entry of the previous page. */
export async function getAuditLogs(filters: AuditLogFilters, before?: string) {
  const { data } = await axiosInstance.get<AuditLog[] | null>('/api/cms/audit-logs', {
    params: { ...filters, before, limit: AUDIT_LOG_PAGE_SIZE },
  });
  return data ?? [];
}
