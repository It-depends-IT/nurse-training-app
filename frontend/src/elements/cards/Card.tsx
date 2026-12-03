import type { ComponentPropsWithoutRef } from 'react';

type CardTone = 'default' | 'warning' | 'success' | 'neutral' | 'hero';

interface CardProps extends ComponentPropsWithoutRef<'section'> {
  tone?: CardTone;
  /** `l` is the 16px radius of content cards, `m` the 8px radius of list cards. */
  radius?: 'm' | 'l';
  padding?: 'none' | 'md' | 'lg';
}

const TONES: Record<CardTone, string> = {
  default: 'border-line bg-card',
  warning: 'border-warning bg-card',
  success: 'border-success bg-card',
  neutral: 'border-neutral-status bg-card',
  hero: 'border-line bg-hero',
};

const PADDING = { none: '', md: 'p-6', lg: 'p-7' };

export default function Card({ tone = 'default', radius = 'l', padding = 'md', className, ...rest }: CardProps) {
  return (
    <section
      className={[
        'border',
        radius === 'l' ? 'rounded-[var(--radius-l)]' : 'rounded-[var(--radius-s)]',
        TONES[tone],
        PADDING[padding],
        className,
      ]
        .filter(Boolean)
        .join(' ')}
      {...rest}
    />
  );
}
