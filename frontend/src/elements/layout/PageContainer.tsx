import { type ReactNode, useEffect } from 'react';

interface PageContainerProps {
  /** Browser tab title. */
  title: string;
  children: ReactNode;
  className?: string;
}

/** The content area under the header: 1200px wide like the design frames, with the design's 47px gutters. */
export default function PageContainer({ title, children, className }: PageContainerProps) {
  useEffect(() => {
    document.title = `${title} · Kraamafdeling Oefenen`;
  }, [title]);

  return (
    <main
      id='main'
      className={['mx-auto w-full max-w-[1200px] px-5 pt-8 pb-16 md:px-[47px]', className].filter(Boolean).join(' ')}
    >
      {children}
    </main>
  );
}
