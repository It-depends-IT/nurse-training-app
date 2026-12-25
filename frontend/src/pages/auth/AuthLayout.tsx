import { type ReactNode, useEffect } from 'react';
import babyIllustration from '@/assets/images/illustration-baby.png';
import motherIllustration from '@/assets/images/illustration-mother.png';
import UmcgLogo from '@/elements/layout/UmcgLogo.tsx';

interface AuthLayoutProps {
  /** Browser tab title. */
  title: string;
  children: ReactNode;
}

/** The login frame of the design: the peach introduction on the left, the form card on the right. */
export default function AuthLayout({ title, children }: AuthLayoutProps) {
  useEffect(() => {
    document.title = `${title} · Kraamafdeling Oefenen`;
  }, [title]);

  return (
    <div className='grid min-h-screen lg:grid-cols-[minmax(0,660px)_1fr]'>
      <aside className='overflow-hidden bg-hero px-6 py-8 sm:px-14 sm:py-12'>
        <div className='flex items-center gap-[30px]'>
          <UmcgLogo />
          <span className='font-semibold'>Kraamafdeling Oefenen</span>
        </div>

        <div className='mt-12 flex max-w-[548px] flex-col gap-6'>
          <p className='text-[2rem] leading-10 font-bold sm:text-[2.5rem] sm:leading-[48px]'>
            Oefen voor de momenten die je nog niet hebt meegemaakt.
          </p>
          <p className='font-semibold'>
            Verken situaties rond kraamvrouwen en pasgeborenen. Kies je antwoord, krijg uitleg en reflecteer op je
            aanpak.
          </p>
          <div className='hidden h-[352px] items-center justify-center gap-10 lg:flex' aria-hidden>
            <img src={motherIllustration} alt='' className='h-[250.891px] w-[123.25px] object-contain' />
            <img src={babyIllustration} alt='' className='h-[135.858px] w-[359.89px] object-contain' />
          </div>
        </div>
      </aside>

      <main id='main' className='flex items-start justify-center px-5 py-10 lg:items-center lg:py-12'>
        <div className='w-full max-w-[459px] rounded-[var(--radius-xl)] border border-line bg-card p-8 shadow-[var(--shadow-card)]'>
          {children}
        </div>
      </main>
    </div>
  );
}

export function AuthTitle({ title, description }: { title: string; description?: ReactNode }) {
  return (
    <div className='mb-6 flex flex-col gap-2'>
      <h1 className='text-[2rem] leading-10 font-bold'>{title}</h1>
      {description && <p className='text-ink-secondary'>{description}</p>}
    </div>
  );
}
