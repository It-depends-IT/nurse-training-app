import { notifications } from '@mantine/notifications';
import { httpErrorToHuman } from '@/api/axios.ts';

export const notify = {
  success: (message: string) => notifications.show({ message, color: 'green' }),
  error: (message: string) => notifications.show({ message, color: 'red' }),
  /** Shows the message of an API error. */
  apiError: (error: unknown) => notifications.show({ message: httpErrorToHuman(error), color: 'red' }),
};
