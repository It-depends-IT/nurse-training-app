import { Popover, SegmentedControl, Stack, Text } from '@mantine/core';
import { type LineSpacing, type TextSize, useReadingSettingsStore } from '@/stores/readingSettings.ts';
import classes from './AppHeader.module.css';

export default function ReadingSettingsMenu() {
  const { textSize, lineSpacing, setTextSize, setLineSpacing } = useReadingSettingsStore();

  return (
    <Popover position='bottom-end' shadow='md' radius='lg' withArrow>
      <Popover.Target>
        <button type='button' className={classes.link}>
          Leesinstellingen
        </button>
      </Popover.Target>
      <Popover.Dropdown>
        <Stack gap='md' w={260}>
          <div>
            <Text size='sm' fw={600} mb={6} id='reading-text-size'>
              Tekstgrootte
            </Text>
            <SegmentedControl
              fullWidth
              aria-labelledby='reading-text-size'
              value={textSize}
              onChange={(value) => setTextSize(value as TextSize)}
              data={[
                { value: 'normal', label: 'Normaal' },
                { value: 'large', label: 'Groot' },
                { value: 'larger', label: 'Groter' },
              ]}
            />
          </div>
          <div>
            <Text size='sm' fw={600} mb={6} id='reading-line-spacing'>
              Regelafstand
            </Text>
            <SegmentedControl
              fullWidth
              aria-labelledby='reading-line-spacing'
              value={lineSpacing}
              onChange={(value) => setLineSpacing(value as LineSpacing)}
              data={[
                { value: 'normal', label: 'Normaal' },
                { value: 'wide', label: 'Ruim' },
              ]}
            />
          </div>
        </Stack>
      </Popover.Dropdown>
    </Popover>
  );
}
