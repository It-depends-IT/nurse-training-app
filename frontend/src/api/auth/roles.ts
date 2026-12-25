import type { Role, RolePermissionDto } from '@/lib/types/api.ts';
import { axiosInstance } from '@/api/axios.ts';

export interface RoleInput {
  name: string;
  description: string | null;
  is_default: boolean;
  permissions: RolePermissionDto[];
}

export async function getRoles(companyId: string) {
  const { data } = await axiosInstance.get<Role[] | null>(`/api/auth/companies/${companyId}/roles`);
  return data ?? [];
}

export async function createRole(companyId: string, body: RoleInput) {
  const { data } = await axiosInstance.post<Role>(`/api/auth/companies/${companyId}/roles`, body);
  return data;
}

export async function updateRole(companyId: string, roleId: string, body: RoleInput) {
  const { data } = await axiosInstance.put<Role>(`/api/auth/companies/${companyId}/roles/${roleId}`, body);
  return data;
}

export async function deleteRole(companyId: string, roleId: string) {
  await axiosInstance.delete(`/api/auth/companies/${companyId}/roles/${roleId}`);
}

export async function getUserRoles(companyId: string, userId: string) {
  const { data } = await axiosInstance.get<Role[] | null>(`/api/auth/companies/${companyId}/users/${userId}/roles`);
  return data ?? [];
}

export async function addUserRole(companyId: string, userId: string, roleId: string) {
  await axiosInstance.post(`/api/auth/companies/${companyId}/users/${userId}/roles`, { role_uuid: roleId });
}

export async function removeUserRole(companyId: string, userId: string, roleId: string) {
  await axiosInstance.delete(`/api/auth/companies/${companyId}/users/${userId}/roles/${roleId}`);
}
