import { sql } from 'drizzle-orm';
import {
  type AnyPgColumn,
  boolean,
  integer,
  pgEnum,
  pgTable,
  primaryKey,
  text,
  timestamp,
  uuid,
  varchar,
} from 'drizzle-orm/pg-core';

export const userStatusEnum = pgEnum('user_status', ['ONBOARDING', 'ONBOARDING_EXTENDED', 'ACTIVE', 'INACTIVE']);
export const caseTypeEnum = pgEnum('case_type', ['CASE', 'TEST']);
export const caseStatusEnum = pgEnum('case_status', ['NOT_STARTED', 'DOING', 'COMPLETED', 'EXTENDED']);
export const questionTypeEnum = pgEnum('question_type', ['MULTIPLE_CHOICE', 'IMAGE', 'TRUE_FALSE']);
export const optionSortTypeEnum = pgEnum('option_sort_type', ['INDEX', 'RANDOM']);

export const companiesTable = pgTable('companies', {
  uuid: uuid().default(sql`gen_random_uuid()`).primaryKey().notNull(),
  name: varchar({ length: 255 }),
  description: text(),
  domain: varchar({ length: 255 }),
});

export const companyDepartmentsTable = pgTable('company_departments', {
  uuid: uuid().default(sql`gen_random_uuid()`).primaryKey().notNull(),
  name: varchar({ length: 255 }),
  description: text(),
  company_uuid: uuid()
    .references(() => companiesTable.uuid, { onDelete: 'cascade' })
    .notNull(),
});

export const usersTable = pgTable('users', {
  uuid: uuid().default(sql`gen_random_uuid()`).primaryKey().notNull(),
  name_first: varchar({ length: 255 }),
  name_last: varchar({ length: 255 }),
  email: varchar({ length: 255 }).notNull(),
  status: userStatusEnum().notNull(),
  company_uuid: uuid()
    .references(() => companiesTable.uuid, { onDelete: 'cascade' })
    .notNull(),
  created: timestamp().defaultNow().notNull(),
});

export const userDepartmentsTable = pgTable(
  'user_departments',
  {
    user_uuid: uuid()
      .references(() => usersTable.uuid, { onDelete: 'cascade' })
      .notNull(),
    department_uuid: uuid()
      .references(() => companyDepartmentsTable.uuid, { onDelete: 'cascade' })
      .notNull(),
  },
  (table) => [primaryKey({ columns: [table.user_uuid, table.department_uuid] })],
);

export const assetsTable = pgTable('assets', {
  uuid: uuid().default(sql`gen_random_uuid()`).primaryKey().notNull(),
  collection: varchar({ length: 255 }),
  filename: varchar({ length: 255 }),
  path: varchar({ length: 255 }),
  mimetype: varchar({ length: 255 }),
  size: integer(),
  model: varchar({ length: 255 }),
  model_id: uuid(),
  created: timestamp().defaultNow().notNull(),
});

export const modulesTable = pgTable('modules', {
  uuid: uuid().default(sql`gen_random_uuid()`).primaryKey().notNull(),
  department_uuid: uuid()
    .references(() => companyDepartmentsTable.uuid, { onDelete: 'cascade' })
    .notNull(),
  title: varchar({ length: 255 }),
  description: text(),
  estimated_study_time: integer(),
});

export const theoryTable = pgTable('theory', {
  uuid: uuid().default(sql`gen_random_uuid()`).primaryKey().notNull(),
  module_uuid: uuid()
    .references(() => modulesTable.uuid, { onDelete: 'cascade' })
    .notNull(),
  name: varchar({ length: 255 }),
  description: text(),
  estimated_study_time: integer(),
  sort_index: integer().notNull(),
});

export const casesTable = pgTable('cases', {
  uuid: uuid().default(sql`gen_random_uuid()`).primaryKey().notNull(),
  module_uuid: uuid()
    .references(() => modulesTable.uuid, { onDelete: 'cascade' })
    .notNull(),
  name: varchar({ length: 255 }),
  description: text(),
  type: caseTypeEnum().notNull(),
  background_text: text(),
  estimated_study_time: integer(),
  start_question_uuid: uuid().references((): AnyPgColumn => questionsTable.uuid, { onDelete: 'set null' }),
  sort_index: integer().notNull(),
});

export const termsTable = pgTable('terms', {
  uuid: uuid().default(sql`gen_random_uuid()`).primaryKey().notNull(),
  case_uuid: uuid()
    .references(() => casesTable.uuid, { onDelete: 'cascade' })
    .notNull(),
  term: varchar({ length: 255 }),
  description: text(),
});

export const questionsTable = pgTable('questions', {
  uuid: uuid().default(sql`gen_random_uuid()`).primaryKey().notNull(),
  case_uuid: uuid()
    .references((): AnyPgColumn => casesTable.uuid, { onDelete: 'cascade' })
    .notNull(),
  description: text(),
  type: questionTypeEnum().notNull(),
  option_sort_type: optionSortTypeEnum().notNull(),
});

export const optionsTable = pgTable('options', {
  uuid: uuid().default(sql`gen_random_uuid()`).primaryKey().notNull(),
  question_uuid: uuid()
    .references(() => questionsTable.uuid, { onDelete: 'cascade' })
    .notNull(),
  next_question_uuid: uuid().references(() => questionsTable.uuid, { onDelete: 'set null' }),
  ends_case: boolean().default(false).notNull(),
  text: text(),
  image_uuid: uuid().references(() => assetsTable.uuid, { onDelete: 'set null' }),
  sort_index: integer().notNull(),
});

export const userCaseProgressTable = pgTable(
  'user_case_progress',
  {
    user_uuid: uuid()
      .references(() => usersTable.uuid, { onDelete: 'cascade' })
      .notNull(),
    case_uuid: uuid()
      .references(() => casesTable.uuid, { onDelete: 'cascade' })
      .notNull(),
    status: caseStatusEnum().default('NOT_STARTED').notNull(),
    started_at: timestamp(),
    deadline: timestamp(),
    current_question_uuid: uuid().references(() => questionsTable.uuid, { onDelete: 'set null' }),
    completed_at: timestamp(),
  },
  (table) => [primaryKey({ columns: [table.user_uuid, table.case_uuid] })],
);
