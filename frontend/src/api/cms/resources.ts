import type {
  Case,
  CaseType,
  Company,
  CompanyBranding,
  CompanyDepartment,
  ContentStatus,
  CourseReminderSetting,
  Module,
  Option,
  OptionSortType,
  Question,
  QuestionType,
  Term,
  Theory,
  User,
  UserStatus,
} from '@/lib/types/api.ts';
import { crudApi } from '@/api/cms/crud.ts';

/** Content is archived by deleting it, so it can't be saved with that status. */
export type EditableContentStatus = Exclude<ContentStatus, 'ARCHIVED'>;

export interface CompanyInput {
  name: string | null;
  description: string | null;
  domain: string | null;
}

export interface CompanyDepartmentInput {
  company_uuid: string;
  name: string | null;
  description: string | null;
}

export interface ModuleInput {
  department_uuid: string;
  title: string | null;
  description: string | null;
  estimated_study_time: number | null;
  certificate_enabled: boolean;
  certificate_validity_months: number | null;
  status?: EditableContentStatus;
  /** Only on update: issue certificates to users who already completed every case. */
  issue_existing_certificates?: boolean;
}

export interface CaseInput {
  module_uuid: string;
  name: string | null;
  description: string | null;
  background_text: string | null;
  estimated_study_time: number | null;
  sort_index: number;
  type: CaseType;
  start_question_uuid: string | null;
  status?: EditableContentStatus;
}

export interface TheoryInput {
  module_uuid: string;
  name: string | null;
  description: string | null;
  estimated_study_time: number | null;
  sort_index: number;
  status?: EditableContentStatus;
}

export interface TermInput {
  case_uuid: string;
  term: string | null;
  description: string | null;
}

export interface QuestionInput {
  case_uuid: string;
  description: string | null;
  type: QuestionType;
  option_sort_type: OptionSortType;
  image_uuid: string | null;
}

export interface OptionInput {
  question_uuid: string;
  text: string | null;
  explanation: string | null;
  is_correct: boolean;
  ends_case: boolean;
  next_question_uuid: string | null;
  image_uuid: string | null;
  sort_index: number;
}

export interface UserInput {
  company_uuid: string;
  email: string;
  name_first: string | null;
  name_last: string | null;
  status: UserStatus;
}

export interface CompanyBrandingInput {
  company_uuid: string;
  primary_color: string;
  secondary_color: string;
  logo_asset_uuid: string | null;
}

export type CourseReminderSettingInput = Omit<CourseReminderSetting, 'uuid'>;

export const companiesApi = crudApi<Company, CompanyInput>('companies');
export const departmentsApi = crudApi<CompanyDepartment, CompanyDepartmentInput>('company-departments');
export const modulesApi = crudApi<Module, ModuleInput>('modules');
export const casesApi = crudApi<Case, CaseInput>('cases');
export const theoriesApi = crudApi<Theory, TheoryInput>('theories');
export const termsApi = crudApi<Term, TermInput>('terms');
export const questionsApi = crudApi<Question, QuestionInput>('questions');
export const optionsApi = crudApi<Option, OptionInput>('options');
export const usersApi = crudApi<User, UserInput>('users');
export const brandingsApi = crudApi<CompanyBranding, CompanyBrandingInput>('company-brandings');
export const reminderSettingsApi = crudApi<CourseReminderSetting, CourseReminderSettingInput>(
  'course-reminder-settings',
);

/**
 * Copies the writable fields of a stored case, so one field can be changed without losing the others. The status is
 * left out: the backend then keeps the current one.
 */
export function caseToInput(stored: Case): CaseInput {
  return {
    module_uuid: stored.module_uuid,
    name: stored.name,
    description: stored.description,
    background_text: stored.background_text,
    estimated_study_time: stored.estimated_study_time,
    sort_index: stored.sort_index,
    type: stored.type,
    start_question_uuid: stored.start_question_uuid,
  };
}

export function optionToInput(stored: Option): OptionInput {
  return {
    question_uuid: stored.question_uuid,
    text: stored.text,
    explanation: stored.explanation,
    is_correct: stored.is_correct,
    ends_case: stored.ends_case,
    next_question_uuid: stored.next_question_uuid,
    image_uuid: stored.image_uuid,
    sort_index: stored.sort_index,
  };
}
