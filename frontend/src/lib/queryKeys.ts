/** Query keys, grouped per service so a whole group can be invalidated at once. */
export const queryKeys = {
  me: ['auth', 'me'] as const,
  sessions: ['auth', 'sessions'] as const,
  passkeys: ['auth', 'passkeys'] as const,
  roles: (companyId: string) => ['auth', 'roles', companyId] as const,
  userRoles: (companyId: string, userId: string) => ['auth', 'roles', companyId, 'user', userId] as const,

  courses: {
    all: ['courses'] as const,
    modules: ['courses', 'modules'] as const,
    module: (moduleId: string) => ['courses', 'modules', moduleId] as const,
    cases: (moduleId: string) => ['courses', 'modules', moduleId, 'cases'] as const,
    case: (moduleId: string, caseId: string) => ['courses', 'modules', moduleId, 'cases', caseId] as const,
    currentQuestion: (moduleId: string, caseId: string) =>
      ['courses', 'modules', moduleId, 'cases', caseId, 'question'] as const,
    terms: (moduleId: string, caseId: string) => ['courses', 'modules', moduleId, 'cases', caseId, 'terms'] as const,
    theories: (moduleId: string) => ['courses', 'modules', moduleId, 'theory'] as const,
    theory: (moduleId: string, theoryId: string) => ['courses', 'modules', moduleId, 'theory', theoryId] as const,
    certificates: ['courses', 'certificates'] as const,
  },

  cms: {
    all: ['cms'] as const,
    list: (resource: string) => ['cms', resource] as const,
    item: (resource: string, id: string) => ['cms', resource, id] as const,
  },
};
