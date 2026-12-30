import { Center, Loader } from '@mantine/core';

function Spinner({ size = 'md' }: { size?: 'sm' | 'md' | 'lg' }) {
  return <Loader size={size} color='brand' aria-label='Laden…' />;
}

Spinner.Centered = function CenteredSpinner() {
  return (
    <Center className='min-h-[50vh] w-full'>
      <Spinner size='lg' />
    </Center>
  );
};

export default Spinner;
