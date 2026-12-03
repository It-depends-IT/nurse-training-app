import { MantineProvider } from '@mantine/core';
import { ModalsProvider } from '@mantine/modals';
import { Notifications } from '@mantine/notifications';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useEffect } from 'react';
import { BrowserRouter } from 'react-router';
import { getHttpStatus } from '@/api/axios.ts';
import { cssVariablesResolver, theme } from '@/lib/theme.ts';
import RouterRoutes from '@/RouterRoutes.tsx';
import { applyReadingSettings, useReadingSettingsStore } from '@/stores/readingSettings.ts';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: true,
      staleTime: 10_000,
      // Client errors (not found, no access) won't fix themselves
      retry: (failureCount, error) => {
        const status = getHttpStatus(error);
        return (status === null || status >= 500) && failureCount < 2;
      },
    },
  },
});

function ReadingSettingsApplier() {
  const textSize = useReadingSettingsStore((state) => state.textSize);
  const lineSpacing = useReadingSettingsStore((state) => state.lineSpacing);

  useEffect(() => applyReadingSettings({ textSize, lineSpacing }), [textSize, lineSpacing]);

  return null;
}

export default function App() {
  return (
    <MantineProvider theme={theme} cssVariablesResolver={cssVariablesResolver} forceColorScheme='light'>
      <QueryClientProvider client={queryClient}>
        <ModalsProvider>
          <Notifications position='top-right' />
          <ReadingSettingsApplier />
          <BrowserRouter>
            <RouterRoutes />
          </BrowserRouter>
        </ModalsProvider>
      </QueryClientProvider>
    </MantineProvider>
  );
}
