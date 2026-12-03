import DOMPurify from 'dompurify';

const ALLOWED_TAGS = [
  'p', 'br', 'strong', 'b', 'em', 'i', 'u', 's', 'h1', 'h2', 'h3', 'ul', 'ol', 'li', 'blockquote', 'a', 'code', 'hr',
];

/** Content written before the rich text editor existed (and seed data) is plain text. */
export function isHtml(value: string) {
  return /<\/?[a-z][\s\S]*>/i.test(value);
}

export function sanitizeHtml(html: string) {
  return DOMPurify.sanitize(html, {
    ALLOWED_TAGS,
    ALLOWED_ATTR: ['href', 'target', 'rel'],
  });
}

/** Plain text of stored content, for previews and search. */
export function toPlainText(value: string | null | undefined) {
  if (!value) return '';
  if (!isHtml(value)) return value;

  const element = document.createElement('div');
  element.innerHTML = sanitizeHtml(value);
  return element.textContent ?? '';
}

/** The editor always produces at least an empty paragraph; store that as no content. */
export function emptyToNull(html: string) {
  return toPlainText(html).trim() === '' ? null : html;
}
