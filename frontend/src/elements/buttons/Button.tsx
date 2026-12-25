import { Button as MantineButton, type ButtonProps as MantineButtonProps, createPolymorphicComponent } from '@mantine/core';
import { forwardRef } from 'react';
import classes from './Button.module.css';

export type ButtonVariant = 'primary' | 'secondary' | 'subtle' | 'danger';

export interface ButtonProps extends Omit<MantineButtonProps, 'variant'> {
  variant?: ButtonVariant;
  /** `lg` is the 48px target of the design's "Onboarding / Button", `sm` the 30px buttons in cards. */
  size?: 'sm' | 'md' | 'lg';
  type?: 'button' | 'submit' | 'reset';
}

const SIZES = { sm: 30, md: 36, lg: 48 };

const Button = forwardRef<HTMLButtonElement, ButtonProps & React.ComponentPropsWithoutRef<'button'>>(
  ({ variant = 'primary', size = 'md', type = 'button', className, ...rest }, ref) => (
    <MantineButton
      ref={ref}
      type={type}
      h={SIZES[size]}
      // Mantine puts the variant in data-variant, which Button.module.css styles
      variant={variant}
      data-button-size={size}
      className={[classes.button, className].filter(Boolean).join(' ')}
      {...rest}
    />
  ),
);

export default createPolymorphicComponent<'button', ButtonProps>(Button);
