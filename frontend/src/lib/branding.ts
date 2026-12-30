import type { CurrentUserBranding } from '@/lib/types/api.ts';

type Rgb = [number, number, number];

const WHITE: Rgb = [255, 255, 255];
const BLACK: Rgb = [0, 0, 0];
/** `--color-text-primary` */
const INK: Rgb = [43, 33, 24];

function parse(hex: string): Rgb {
  const value = Number.parseInt(hex.slice(1), 16);
  return [(value >> 16) & 255, (value >> 8) & 255, value & 255];
}

function format(color: Rgb) {
  return `#${color.map((channel) => Math.round(channel).toString(16).padStart(2, '0')).join('')}`;
}

function mix(color: Rgb, other: Rgb, amount: number): Rgb {
  return color.map((channel, index) => channel + (other[index] - channel) * amount) as Rgb;
}

/** WCAG relative luminance. */
function luminance(color: Rgb) {
  const [r, g, b] = color.map((channel) => {
    const value = channel / 255;
    return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: Rgb, b: Rgb) {
  const [light, dark] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (light + 0.05) / (dark + 0.05);
}

/** Moves a colour towards `target` until it has enough contrast with the colour it is combined with. */
function adjust(color: Rgb, target: Rgb, against: Rgb, minimum: number) {
  let result = color;
  for (let step = 1; step <= 20 && contrast(result, against) < minimum; step++) {
    result = mix(color, target, step / 20);
  }
  return result;
}

/**
 * The design tokens of app.css in the colours of the company. Companies can pick any colour, so a primary colour too
 * light for links and white button text is darkened, and a secondary colour too dark behind text is lightened.
 */
export function brandingVariables(branding: CurrentUserBranding): Record<string, string> {
  const primary = adjust(parse(branding.primary_color), BLACK, WHITE, 4.5);
  const hover = format(mix(primary, BLACK, 0.18));
  const hero = adjust(parse(branding.secondary_color), WHITE, INK, 7);

  return {
    '--color-brand-primary': format(primary),
    '--color-brand-primary-hover': hover,
    '--color-brand-hero': format(hero),
    '--mantine-color-brand-6': format(primary),
    '--mantine-color-brand-filled': format(primary),
    '--mantine-color-brand-filled-hover': hover,
  };
}
