import classes from './ChoiceCard.module.css';

interface ChoiceCardProps {
  text: string | null;
  imageUrl?: string;
  /** Several cards of the question can be selected at once. */
  multiple?: boolean;
  selected: boolean;
  disabled?: boolean;
  onSelect: () => void;
}

/** One answer of a question, the "Choice Card" of the design. */
export default function ChoiceCard({
  text,
  imageUrl,
  multiple = false,
  selected,
  disabled,
  onSelect,
}: ChoiceCardProps) {
  return (
    <button
      type='button'
      role={multiple ? 'checkbox' : 'radio'}
      aria-checked={selected}
      disabled={disabled}
      className={classes.card}
      onClick={onSelect}
    >
      <span className={classes.marker} aria-hidden />
      <span className='flex min-w-0 flex-1 flex-col gap-3'>
        {imageUrl && (
          <img
            src={imageUrl}
            alt={text ? '' : 'Antwoord zonder tekst'}
            className='max-h-[220px] w-full rounded-[var(--radius-s)] object-contain'
          />
        )}
        {text && <span className='font-semibold'>{text}</span>}
      </span>
    </button>
  );
}
