import { useMemo } from 'react';
import { isHtml, sanitizeHtml } from '@/lib/richText.ts';

/** Renders content from the rich text editor, sanitized; plain text keeps its line breaks. */
export default function RichText({ value, className }: { value: string | null | undefined; className?: string }) {
  const html = useMemo(() => (value && isHtml(value) ? sanitizeHtml(value) : null), [value]);

  if (!value) return null;

  if (html === null) {
    return <div className={['rich-text rich-text--plain', className].filter(Boolean).join(' ')}>{value}</div>;
  }

  return (
    <div className={['rich-text', className].filter(Boolean).join(' ')} dangerouslySetInnerHTML={{ __html: html }} />
  );
}
