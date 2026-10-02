import { sql } from 'drizzle-orm';
import { pgTable, timestamp, uuid, varchar } from 'drizzle-orm/pg-core';

export const UTF8_MAX_SCALAR_SIZE = 4;

export const usersTable = pgTable('users', {
  uuid: uuid().default(sql`gen_random_uuid()`).primaryKey().notNull(),
  name_first: varchar({ length: 255 }),
  name_last: varchar({ length: 255 }),
  email: varchar({ length: 255 }).notNull(),
  created: timestamp().defaultNow().notNull(),
});
