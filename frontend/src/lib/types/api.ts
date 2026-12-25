/*
 * Types of the Nurse Training App API, mirroring the OpenAPI spec served at /api/docs/openapi.json.
 * Relations (`company`, `module`, ...) are only filled when the backend preloads them.
 */

export type UserStatus = 'ONBOARDING' | 'ONBOARDING_EXTENDED' | 'ACTIVE' | 'INACTIVE';
export type CaseType = 'CASE' | 'TEST';
export type CaseStatus = 'NOT_STARTED' | 'DOING' | 'COMPLETED' | 'EXTENDED' | 'FAILED';
export type QuestionType = 'MULTIPLE_CHOICE' | 'IMAGE' | 'TRUE_FALSE';
export type OptionSortType = 'INDEX' | 'RANDOM';
export type RoleType = 'GENERAL_ADMIN' | 'COMPANY_ADMIN' | 'CUSTOM';
export type PermissionAccess = 'READ' | 'WRITE';
export type PermissionResource =
  | 'USERS'
  | 'DEPARTMENTS'
  | 'USER_DEPARTMENTS'
  | 'MODULES'
  | 'THEORIES'
  | 'CASES'
  | 'TERMS'
  | 'QUESTIONS'
  | 'OPTIONS'
  | 'USER_CASE_PROGRESS'
  | 'ROLES';
export type LoginMethod = 'PASSWORD' | 'PASSKEY';

export interface Company {
  uuid: string;
  name: string | null;
  description: string | null;
  domain: string | null;
}

export interface CompanyDepartment {
  uuid: string;
  company_uuid: string;
  name: string | null;
  description: string | null;
  company?: Company;
}

export interface User {
  uuid: string;
  company_uuid: string;
  email: string;
  name_first: string | null;
  name_last: string | null;
  status: UserStatus;
  totp_enabled: boolean;
  email_verified_at: string | null;
  created: string;
  company?: Company;
}

export interface RolePermissionDto {
  resource: PermissionResource;
  access: PermissionAccess;
}

export interface CurrentUser extends User {
  company_admin?: boolean;
  general_admin?: boolean;
  permissions: RolePermissionDto[] | null;
}

export interface Module {
  uuid: string;
  department_uuid: string;
  title: string | null;
  description: string | null;
  estimated_study_time: number | null;
  certificate_enabled: boolean;
  department?: CompanyDepartment;
}

export interface Case {
  uuid: string;
  module_uuid: string;
  name: string | null;
  description: string | null;
  background_text: string | null;
  estimated_study_time: number | null;
  sort_index: number;
  type: CaseType;
  start_question_uuid: string | null;
  module?: Module;
  start_question?: Question;
}

export interface Question {
  uuid: string;
  case_uuid: string;
  description: string | null;
  type: QuestionType;
  option_sort_type: OptionSortType;
  case?: Case;
}

export interface Asset {
  uuid: string;
  collection: string | null;
  filename: string | null;
  mimetype: string | null;
  model: string | null;
  model_id: string | null;
  path: string | null;
  size: number | null;
  created: string;
}

export interface Option {
  uuid: string;
  question_uuid: string;
  text: string | null;
  explanation: string | null;
  is_correct: boolean;
  ends_case: boolean;
  next_question_uuid: string | null;
  image_uuid: string | null;
  sort_index: number;
  image?: Asset;
}

export interface Term {
  uuid: string;
  case_uuid: string;
  term: string | null;
  description: string | null;
}

export interface Theory {
  uuid: string;
  module_uuid: string;
  name: string | null;
  description: string | null;
  estimated_study_time: number | null;
  sort_index: number;
}

export interface UserCaseProgress {
  user_uuid: string;
  case_uuid: string;
  status: CaseStatus;
  current_question_uuid: string | null;
  started_at: string | null;
  completed_at: string | null;
  deadline: string | null;
  case?: Case;
  user?: User;
}

export interface UserDepartment {
  user_uuid: string;
  department_uuid: string;
  user?: User;
  department?: CompanyDepartment;
}

export interface RolePermission extends RolePermissionDto {
  role_uuid: string;
}

export interface Role {
  uuid: string;
  company_uuid: string | null;
  name: string;
  description: string | null;
  is_default: boolean;
  type: RoleType;
  permissions?: RolePermission[];
}

export interface Session {
  uuid: string;
  created: string;
  expires_at: string;
  ip_address: string | null;
  user_agent: string | null;
  login_method: LoginMethod;
  current: boolean;
}

export interface Passkey {
  uuid: string;
  user_uuid: string;
  name: string;
  created: string;
  last_used: string | null;
}

export interface ModuleCertificate {
  uuid: string;
  user_uuid: string;
  module_uuid: string;
  asset_uuid: string | null;
  issued_at: string;
  sent_at: string | null;
  module?: Module;
}

export interface CaseWithProgress extends Case {
  progress: UserCaseProgress;
}

export interface OptionResponse {
  uuid: string;
  text: string | null;
  image?: Asset;
}

export interface QuestionWithOptions {
  uuid: string;
  case_uuid: string;
  description: string | null;
  type: QuestionType;
  options: OptionResponse[] | null;
}

export interface SubmitQuestionResponse {
  progress: UserCaseProgress;
  /** Only set when the answer ended the case. */
  correct?: boolean;
  /** Only set when the answer was wrong. */
  explanation?: string;
  next_question?: QuestionWithOptions;
}

export interface LoginResponse {
  two_factor_required: boolean;
  challenge_token?: string;
  token?: string;
  expires_at?: string;
  user?: CurrentUser;
}

export interface TotpSetup {
  secret: string;
  url: string;
}

/** RFC 9457 problem details, the error format of every service. */
export interface ProblemDetails {
  type?: string;
  title?: string;
  status?: number;
  detail?: string;
  errors?: { location?: string; message?: string; value?: unknown }[] | null;
}
