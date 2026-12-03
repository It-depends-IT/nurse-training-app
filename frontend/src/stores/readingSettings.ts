import { create } from 'zustand';
import { persist } from 'zustand/middleware';

export type TextSize = 'normal' | 'large' | 'larger';
export type LineSpacing = 'normal' | 'wide';

interface ReadingSettingsStore {
  textSize: TextSize;
  lineSpacing: LineSpacing;
  setTextSize: (textSize: TextSize) => void;
  setLineSpacing: (lineSpacing: LineSpacing) => void;
}

const TEXT_SCALE: Record<TextSize, number> = { normal: 1, large: 1.125, larger: 1.25 };
const LINE_HEIGHT: Record<LineSpacing, number> = { normal: 1.5, wide: 1.8 };

/** Reading settings ("Leesinstellingen") live in this browser only, they are not stored on the account. */
export const useReadingSettingsStore = create<ReadingSettingsStore>()(
  persist(
    (set) => ({
      textSize: 'normal',
      lineSpacing: 'normal',
      setTextSize: (textSize) => set({ textSize }),
      setLineSpacing: (lineSpacing) => set({ lineSpacing }),
    }),
    { name: 'nta.reading-settings' },
  ),
);

export function applyReadingSettings({ textSize, lineSpacing }: Pick<ReadingSettingsStore, 'textSize' | 'lineSpacing'>) {
  const root = document.documentElement.style;
  root.setProperty('--reading-scale', String(TEXT_SCALE[textSize]));
  root.setProperty('--reading-line-height', String(LINE_HEIGHT[lineSpacing]));
}
