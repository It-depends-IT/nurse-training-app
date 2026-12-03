import type {
  CaseWithProgress,
  Module,
  ModuleCertificate,
  QuestionWithOptions,
  SubmitQuestionResponse,
  Term,
  Theory,
  UserCaseProgress,
} from '@/lib/types/api.ts';
import { axiosInstance } from '@/api/axios.ts';

const base = '/api/courses';

export async function getModules() {
  const { data } = await axiosInstance.get<Module[] | null>(`${base}/modules`);
  return data ?? [];
}

export async function getModule(moduleId: string) {
  const { data } = await axiosInstance.get<Module>(`${base}/modules/${moduleId}`);
  return data;
}

export async function getCases(moduleId: string) {
  const { data } = await axiosInstance.get<CaseWithProgress[] | null>(`${base}/modules/${moduleId}/cases`);
  return data ?? [];
}

export async function getCase(moduleId: string, caseId: string) {
  const { data } = await axiosInstance.get<CaseWithProgress>(`${base}/modules/${moduleId}/cases/${caseId}`);
  return data;
}

export async function startCase(moduleId: string, caseId: string) {
  const { data } = await axiosInstance.post<UserCaseProgress>(`${base}/modules/${moduleId}/cases/${caseId}/start`);
  return data;
}

export async function getCurrentQuestion(moduleId: string, caseId: string) {
  const { data } = await axiosInstance.get<QuestionWithOptions>(
    `${base}/modules/${moduleId}/cases/${caseId}/questions/current`,
  );
  return data;
}

export async function submitQuestion(moduleId: string, caseId: string, questionId: string, optionId: string) {
  const { data } = await axiosInstance.post<SubmitQuestionResponse>(
    `${base}/modules/${moduleId}/cases/${caseId}/questions/${questionId}/submit`,
    { option_uuid: optionId },
  );
  return data;
}

export async function getTerms(moduleId: string, caseId: string) {
  const { data } = await axiosInstance.get<Term[] | null>(`${base}/modules/${moduleId}/cases/${caseId}/terms`);
  return data ?? [];
}

export async function getTheories(moduleId: string) {
  const { data } = await axiosInstance.get<Theory[] | null>(`${base}/modules/${moduleId}/theory`);
  return data ?? [];
}

export async function getTheory(moduleId: string, theoryId: string) {
  const { data } = await axiosInstance.get<Theory>(`${base}/modules/${moduleId}/theory/${theoryId}`);
  return data;
}

export async function getCertificates() {
  const { data } = await axiosInstance.get<ModuleCertificate[] | null>(`${base}/certificates`);
  return data ?? [];
}

export async function downloadCertificate(certificateId: string) {
  const { data } = await axiosInstance.get<Blob>(`${base}/certificates/${certificateId}/download`, {
    responseType: 'blob',
  });
  return data;
}
