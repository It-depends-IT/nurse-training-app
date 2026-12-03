import type { CaseStatus, UserCaseProgress, UserDepartment } from '@/lib/types/api.ts';
import { axiosInstance } from '@/api/axios.ts';

export async function getUserDepartments() {
  const { data } = await axiosInstance.get<UserDepartment[] | null>('/api/cms/user-departments');
  return data ?? [];
}

export async function addUserDepartment(userId: string, departmentId: string) {
  const { data } = await axiosInstance.post<UserDepartment>('/api/cms/user-departments', {
    user_uuid: userId,
    department_uuid: departmentId,
  });
  return data;
}

export async function removeUserDepartment(userId: string, departmentId: string) {
  await axiosInstance.delete(`/api/cms/user-departments/${userId}/${departmentId}`);
}

export async function getUserCaseProgress() {
  const { data } = await axiosInstance.get<UserCaseProgress[] | null>('/api/cms/user-case-progress');
  return data ?? [];
}

export interface UpdateUserCaseProgressInput {
  status: CaseStatus;
  current_question_uuid: string | null;
  started_at: string | null;
  completed_at: string | null;
  deadline: string | null;
}

export async function updateUserCaseProgress(userId: string, caseId: string, body: UpdateUserCaseProgressInput) {
  const { data } = await axiosInstance.put<UserCaseProgress>(`/api/cms/user-case-progress/${userId}/${caseId}`, body);
  return data;
}

export async function deleteUserCaseProgress(userId: string, caseId: string) {
  await axiosInstance.delete(`/api/cms/user-case-progress/${userId}/${caseId}`);
}
