import { z } from 'zod';

const email = z.email('Vul een geldig e-mailadres in.').max(255, 'Maximaal 255 tekens.');

export const loginSchema = z.object({
  email: z.string().trim().min(1, 'Vul je e-mailadres in.').max(255),
  password: z.string().min(1, 'Vul je wachtwoord in.').max(128),
});

export const twoFactorSchema = z.object({
  code: z.string().regex(/^[0-9]{6}$/, 'De code bestaat uit 6 cijfers.'),
});

export const registerSchema = z.object({
  email,
  name_first: z.string().trim().max(255, 'Maximaal 255 tekens.'),
  name_last: z.string().trim().max(255, 'Maximaal 255 tekens.'),
});

export const emailSchema = z.object({ email });

export const newPasswordSchema = z
  .object({
    password: z.string().min(8, 'Gebruik minimaal 8 tekens.').max(128, 'Maximaal 128 tekens.'),
    password_confirmation: z.string(),
  })
  .refine((values) => values.password === values.password_confirmation, {
    path: ['password_confirmation'],
    message: 'De wachtwoorden komen niet overeen.',
  });
