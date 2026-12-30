import type { CaseStatus, CaseType, ContentStatus, QuestionType, User, UserStatus } from '@/lib/types/api.ts';

export function fullName(user: Pick<User, 'name_first' | 'name_last' | 'email'> | null | undefined) {
  if (!user) return '';
  const name = [user.name_first, user.name_last].filter(Boolean).join(' ');
  return name || user.email;
}

export const CASE_TYPE_LABELS: Record<CaseType, string> = {
  CASE: 'Casus',
  TEST: 'Eindtoets',
};

export const QUESTION_TYPE_LABELS: Record<QuestionType, string> = {
  MULTIPLE_CHOICE: 'Meerkeuzevraag',
  IMAGE: 'Beeldvraag',
  TRUE_FALSE: 'Goed of fout',
  MULTIPLE_ANSWER: 'Meerdere antwoorden',
};

export const CONTENT_STATUS_LABELS: Record<ContentStatus, string> = {
  CONCEPT: 'Concept',
  PUBLISHED: 'Gepubliceerd',
  ARCHIVED: 'Gearchiveerd',
};

export const USER_STATUS_LABELS: Record<UserStatus, string> = {
  ONBOARDING: 'Inwerken',
  ONBOARDING_EXTENDED: 'Inwerken (verlengd)',
  ACTIVE: 'Actief',
  INACTIVE: 'Inactief',
};

/** The three progress groups of the design: "Nog niet gestart", "Gestart" and "Afgerond". */
export type ProgressGroup = 'not_started' | 'started' | 'completed';

export function progressGroup(status: CaseStatus | undefined): ProgressGroup {
  switch (status) {
    case 'COMPLETED':
      return 'completed';
    case 'DOING':
    case 'EXTENDED':
    case 'FAILED':
      return 'started';
    default:
      return 'not_started';
  }
}

export const CASE_STATUS_LABELS: Record<CaseStatus, string> = {
  NOT_STARTED: 'Nog niet gestart',
  DOING: 'Gestart',
  EXTENDED: 'Gestart (verlengd)',
  FAILED: 'Niet gehaald',
  COMPLETED: 'Afgerond',
};

export function studyTime(minutes: number | null | undefined) {
  if (!minutes) return null;
  if (minutes < 60) return `${minutes} min`;

  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  return rest ? `${hours} u ${rest} min` : `${hours} u`;
}

/** Mirrors `inProgress` in the courses service: the user is on a question of the case. */
export function isInProgress(progress: { status: CaseStatus; current_question_uuid: string | null }) {
  return (progress.status === 'DOING' || progress.status === 'EXTENDED') && progress.current_question_uuid !== null;
}

/** `StartCase` only (re)starts a case that is not in progress and not completed. */
export function canStart(progress: { status: CaseStatus; current_question_uuid: string | null }) {
  return progress.status !== 'COMPLETED' && !isInProgress(progress);
}
