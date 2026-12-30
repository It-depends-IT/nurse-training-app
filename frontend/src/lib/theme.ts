import { createTheme, type MantineColorsTuple } from '@mantine/core';

// Generated around the design's brand colour #b54708 (index 6)
const brand: MantineColorsTuple = [
  '#fff4ec',
  '#ffe3c7',
  '#fcc596',
  '#f6a260',
  '#e57d33',
  '#cf6419',
  '#b54708',
  '#973a05',
  '#7a2f04',
  '#5e2403',
];

export const theme = createTheme({
  primaryColor: 'brand',
  primaryShade: 6,
  colors: { brand },
  black: '#2b2118',
  fontFamily: "'Inter Variable', 'Inter', system-ui, sans-serif",
  headings: {
    fontFamily: "'Inter Variable', 'Inter', system-ui, sans-serif",
    fontWeight: '700',
    sizes: {
      h1: { fontSize: '2rem', lineHeight: '2.5rem' },
      h2: { fontSize: '1.5rem', lineHeight: '2rem', fontWeight: '600' },
      h3: { fontSize: '1.125rem', lineHeight: '1.625rem', fontWeight: '600' },
    },
  },
  defaultRadius: 'md',
  radius: {
    xs: '4px',
    sm: '8px',
    md: '12px',
    lg: '16px',
    xl: '20px',
  },
  cursorType: 'pointer',
  focusRing: 'auto',
  components: {
    Button: {
      defaultProps: { radius: 'sm' },
    },
    TextInput: {
      defaultProps: { size: 'md', radius: 'md' },
    },
    PasswordInput: {
      defaultProps: { size: 'md', radius: 'md' },
    },
    NumberInput: {
      defaultProps: { size: 'md', radius: 'md' },
    },
    Select: {
      defaultProps: { size: 'md', radius: 'md' },
    },
    Textarea: {
      defaultProps: { size: 'md', radius: 'md' },
    },
    Modal: {
      defaultProps: { radius: 'lg', centered: true },
    },
  },
});

/** Mantine CSS variables that follow the design tokens in app.css. */
export const cssVariablesResolver = () => ({
  variables: {},
  light: {
    '--mantine-color-body': 'var(--color-surface-page)',
    '--mantine-color-text': 'var(--color-text-primary)',
    '--mantine-color-dimmed': 'var(--color-text-secondary)',
    '--mantine-color-default-border': 'var(--color-border-strong)',
    '--mantine-color-placeholder': 'var(--color-text-secondary)',
  },
  dark: {},
});
