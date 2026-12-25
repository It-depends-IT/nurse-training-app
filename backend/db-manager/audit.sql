-- Installed by migrateAudit on every migration, so every statement must be repeatable.

-- The company a row belongs to, found through whichever parent it refers to. Null when
-- it belongs to none, or when the parent is already gone.
CREATE OR REPLACE FUNCTION audit_company_uuid(table_name text, changed jsonb) RETURNS uuid
LANGUAGE plpgsql STABLE AS $$
DECLARE
	parent uuid;
BEGIN
	CASE
		WHEN table_name = 'companies' THEN
			RETURN (changed ->> 'uuid')::uuid;
		WHEN changed ? 'company_uuid' THEN
			RETURN (changed ->> 'company_uuid')::uuid;
		WHEN changed ? 'user_uuid' THEN
			SELECT company_uuid INTO parent FROM users WHERE uuid = (changed ->> 'user_uuid')::uuid;
			RETURN parent;
		WHEN changed ? 'role_uuid' THEN
			SELECT company_uuid INTO parent FROM roles WHERE uuid = (changed ->> 'role_uuid')::uuid;
			RETURN parent;
		WHEN changed ? 'department_uuid' THEN
			SELECT company_uuid INTO parent FROM company_departments WHERE uuid = (changed ->> 'department_uuid')::uuid;
			RETURN parent;
		WHEN changed ? 'module_uuid' THEN
			SELECT to_jsonb(modules) INTO changed FROM modules WHERE uuid = (changed ->> 'module_uuid')::uuid;
			RETURN audit_company_uuid('modules', changed);
		WHEN changed ? 'case_uuid' THEN
			SELECT to_jsonb(cases) INTO changed FROM cases WHERE uuid = (changed ->> 'case_uuid')::uuid;
			RETURN audit_company_uuid('cases', changed);
		WHEN changed ? 'question_uuid' THEN
			SELECT to_jsonb(questions) INTO changed FROM questions WHERE uuid = (changed ->> 'question_uuid')::uuid;
			RETURN audit_company_uuid('questions', changed);
		ELSE
			RETURN NULL;
	END CASE;
END
$$;

-- Writes the entry of one changed row. Arguments: the columns of the primary key, the
-- columns that aren't worth an entry, and the columns whose value must stay secret.
CREATE OR REPLACE FUNCTION audit_row_change() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
	key_columns CONSTANT text[] := TG_ARGV[0];
	ignored_columns CONSTANT text[] := TG_ARGV[1];
	secret_columns CONSTANT text[] := TG_ARGV[2];
	origin CONSTANT jsonb := COALESCE(NULLIF(current_setting('audit.context', true), ''), '{}');
	old_row jsonb := '{}';
	new_row jsonb := '{}';
	subject jsonb;
	entry_action audit_action;
	entry_changes jsonb;
	entry_resource_id text;
BEGIN
	IF TG_OP <> 'INSERT' THEN
		old_row := to_jsonb(OLD) - ignored_columns;
	END IF;
	IF TG_OP <> 'DELETE' THEN
		new_row := to_jsonb(NEW) - ignored_columns;
	END IF;

	CASE TG_OP
		WHEN 'INSERT' THEN
			subject := new_row;
			entry_action := 'CREATE';
		WHEN 'UPDATE' THEN
			subject := new_row;
			entry_action := 'UPDATE';
			-- A soft delete. Like for a real one, the entry holds the whole row.
			IF old_row ->> 'deleted_at' IS NULL AND new_row ->> 'deleted_at' IS NOT NULL THEN
				entry_action := 'DELETE';
				new_row := '{}';
			END IF;
		WHEN 'DELETE' THEN
			-- Cleaning up a row that was soft-deleted before, which has its entry already.
			IF old_row ->> 'deleted_at' IS NOT NULL THEN
				RETURN NULL;
			END IF;
			subject := old_row;
			entry_action := 'DELETE';
	END CASE;

	-- Every session is a token row, so these are all logins and logouts there are.
	IF TG_TABLE_NAME = 'tokens' THEN
		IF TG_OP = 'INSERT' THEN
			entry_action := 'LOGIN';
		ELSIF TG_OP = 'UPDATE' AND old_row ->> 'revoked_at' IS NULL AND new_row ->> 'revoked_at' IS NOT NULL THEN
			entry_action := 'SESSION_REVOKED';
		ELSIF TG_OP = 'DELETE' THEN
			-- Sessions that had already ended are only being cleaned up.
			IF old_row ->> 'revoked_at' IS NOT NULL
				OR (old_row ->> 'expires_at')::timestamp <= now() AT TIME ZONE 'UTC' THEN
				RETURN NULL;
			END IF;
			entry_action := 'SESSION_REVOKED';
		END IF;
	END IF;

	SELECT jsonb_object_agg(col, jsonb_strip_nulls(jsonb_build_object(
		'old', CASE WHEN col = ANY (secret_columns) AND old_row ->> col IS NOT NULL THEN '"[REDACTED]"' ELSE old_row -> col END,
		'new', CASE WHEN col = ANY (secret_columns) AND new_row ->> col IS NOT NULL THEN '"[REDACTED]"' ELSE new_row -> col END
	)))
	INTO entry_changes
	FROM jsonb_object_keys(old_row || new_row) AS col
	WHERE old_row ->> col IS DISTINCT FROM new_row ->> col;

	IF entry_changes IS NULL THEN
		RETURN NULL;
	END IF;

	SELECT string_agg(subject ->> col, '/' ORDER BY position)
	INTO entry_resource_id
	FROM unnest(key_columns) WITH ORDINALITY AS keys (col, position);

	INSERT INTO audit_logs (
		action, actor_uuid, actor_email, company_uuid, resource, resource_id, changes,
		service, operation, request_uuid, ip_address, user_agent
	) VALUES (
		entry_action, (origin ->> 'actor_uuid')::uuid, origin ->> 'actor_email',
		audit_company_uuid(TG_TABLE_NAME, subject), TG_TABLE_NAME, entry_resource_id, entry_changes,
		origin ->> 'service', origin ->> 'operation', (origin ->> 'request_uuid')::uuid,
		origin ->> 'ip_address', origin ->> 'user_agent'
	);
	RETURN NULL;
END
$$;

-- Makes audit_logs append-only. The one exception is pruning: a transaction that says it
-- is pruning may delete entries, but never one that is younger than a month, whatever
-- the application was configured or tricked to do.
CREATE OR REPLACE FUNCTION audit_logs_append_only() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
	IF TG_OP = 'DELETE' THEN
		IF current_setting('audit.prune', true) = 'on' AND OLD.created_at < now() - interval '1 month' THEN
			RETURN OLD;
		END IF;
	END IF;

	RAISE EXCEPTION 'audit logs are append-only: % is not allowed', TG_OP
		USING ERRCODE = 'insufficient_privilege',
			HINT = 'Entries older than AUDIT_LOG_RETENTION_MONTHS, which is at least 1, are pruned by queue-worker.';
END
$$;

CREATE OR REPLACE TRIGGER audit_logs_append_only
	BEFORE UPDATE OR DELETE ON audit_logs
	FOR EACH ROW EXECUTE FUNCTION audit_logs_append_only();
CREATE OR REPLACE TRIGGER audit_logs_no_truncate
	BEFORE TRUNCATE ON audit_logs
	FOR EACH STATEMENT EXECUTE FUNCTION audit_logs_append_only();

-- ALWAYS: also when a session turns triggers off with session_replication_role.
ALTER TABLE audit_logs ENABLE ALWAYS TRIGGER audit_logs_append_only;
ALTER TABLE audit_logs ENABLE ALWAYS TRIGGER audit_logs_no_truncate;
