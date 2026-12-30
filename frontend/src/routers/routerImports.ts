/** Each area of the app is its own chunk, loaded when it is first visited. */
export const routerImports = {
  authentication: () => import('@/routers/AuthenticationRouter.tsx'),
  courses: () => import('@/routers/CoursesRouter.tsx'),
  admin: () => import('@/routers/AdminRouter.tsx'),
};
