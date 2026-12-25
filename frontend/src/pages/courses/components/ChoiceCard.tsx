import classes from './ChoiceCard.module.css';

interface ChoiceCardProps {
  text: string;
  selected: boolean;
  disabled?: boolean;
  onSelect: () => void;
}

/** One answer of a question, the "Choice Card" of the design. */
export default function ChoiceCard({ text, selected, disabled, onSelect }: ChoiceCardProps) {
  return (
    <button
      type='button'
      role='radio'
      aria-checked={selected}
      disabled={disabled}
      className={classes.card}
      onClick={onSelect}
    >
      <span className={classes.marker} aria-hidden />
      <span className='font-semibold'>{text}</span>
    </button>
  );
}
