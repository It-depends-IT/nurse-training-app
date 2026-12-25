import type { ComponentType } from 'react';
import AccountSecurity from '@/pages/account/AccountSecurity.tsx';
import CaseIntro from '@/pages/courses/CaseIntro.tsx';
import CasePlayer from '@/pages/courses/CasePlayer.tsx';
import Certificates from '@/pages/courses/Certificates.tsx';
import CoursesHome from '@/pages/courses/CoursesHome.tsx';
import ModulePage from '@/pages/courses/ModulePage.tsx';
import TheoryPage from '@/pages/courses/TheoryPage.tsx';

export interface RouteDefinition {
  path: string;
  element: ComponentType;
}

/** The trainee side: following modules and cases. */
const coursesRoutes: RouteDefinition[] = [
  { path: '/', element: CoursesHome },
  { path: '/modules/:moduleId', element: ModulePage },
  { path: '/modules/:moduleId/theory/:theoryId', element: TheoryPage },
  { path: '/modules/:moduleId/cases/:caseId', element: CaseIntro },
  { path: '/modules/:moduleId/cases/:caseId/play', element: CasePlayer },
  { path: '/certificates', element: Certificates },
  { path: '/account', element: AccountSecurity },
];

export default coursesRoutes;
