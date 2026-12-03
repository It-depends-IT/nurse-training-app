import { Route, Routes } from 'react-router';
import ScreenBlock from '@/elements/feedback/ScreenBlock.tsx';
import coursesRoutes from '@/routers/routes/coursesRoutes.ts';

export default function CoursesRouter() {
  return (
    <Routes>
      {coursesRoutes.map(({ path, element: Element }) => (
        <Route key={path} path={path} element={<Element />} />
      ))}
      <Route
        path='*'
        element={
          <ScreenBlock title='Pagina niet gevonden' backTo='/'>
            Deze pagina bestaat niet (meer).
          </ScreenBlock>
        }
      />
    </Routes>
  );
}
