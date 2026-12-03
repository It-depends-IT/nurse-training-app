import classes from './FilterChips.module.css';

export interface FilterChipOption<T extends string> {
  value: T;
  label: string;
}

interface FilterChipsProps<T extends string> {
  label: string;
  options: FilterChipOption<T>[];
  value: T;
  onChange: (value: T) => void;
}

/** The pill toggles of the design ("Casussen / Theorie / Eindtoets", "Actief / Inactief"). */
export default function FilterChips<T extends string>({ label, options, value, onChange }: FilterChipsProps<T>) {
  return (
    <div role='radiogroup' aria-label={label} className='flex flex-wrap gap-2'>
      {options.map((option) => (
        <button
          key={option.value}
          type='button'
          role='radio'
          aria-checked={option.value === value}
          className={classes.chip}
          onClick={() => onChange(option.value)}
        >
          {option.label}
        </button>
      ))}
    </div>
  );
}
