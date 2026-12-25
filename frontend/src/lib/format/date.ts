const dateTimeFormat = new Intl.DateTimeFormat('nl-NL', { dateStyle: 'long', timeStyle: 'short' });
const dateFormat = new Intl.DateTimeFormat('nl-NL', { dateStyle: 'long' });
const relativeFormat = new Intl.RelativeTimeFormat('nl-NL', { numeric: 'auto' });

export function formatDateTime(value: string | null | undefined) {
  return value ? dateTimeFormat.format(new Date(value)) : '';
}

export function formatDate(value: string | null | undefined) {
  return value ? dateFormat.format(new Date(value)) : '';
}

/** "vandaag", "gisteren", "3 dagen geleden" */
export function formatRelativeDay(value: string | null | undefined) {
  if (!value) return '';

  const startOfDay = (date: Date) => new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime();
  const days = Math.round((startOfDay(new Date(value)) - startOfDay(new Date())) / 86_400_000);
  const label = relativeFormat.format(days, 'day');

  return label.charAt(0).toUpperCase() + label.slice(1);
}
