BEGIN;

-- Non-login ownership and capability roles.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'atlas_fencing_owner') THEN
        CREATE ROLE atlas_fencing_owner NOLOGIN;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'atlas_app_role') THEN
        CREATE ROLE atlas_app_role NOLOGIN;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'atlas_lease_role') THEN
        CREATE ROLE atlas_lease_role NOLOGIN;
    END IF;
END
$$;

-- Required schema.
CREATE TABLE IF NOT EXISTS public.atlas_fencing_state (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    token BIGINT NOT NULL CHECK (token >= 0)
);

INSERT INTO public.atlas_fencing_state (id, token)
VALUES (1, 0)
ON CONFLICT (id) DO NOTHING;

-- The protected-record sequence must be controlled by the table owner.
-- Prevent untrusted roles from creating objects in the SECURITY DEFINER search path.
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
REVOKE CREATE ON SCHEMA public FROM atlas_app_role, atlas_lease_role;
GRANT USAGE, CREATE ON SCHEMA public TO atlas_fencing_owner;
GRANT USAGE ON SCHEMA public TO atlas_app_role, atlas_lease_role;

CREATE TABLE IF NOT EXISTS public.atlas_protected_records (
    id BIGSERIAL PRIMARY KEY,
    region TEXT NOT NULL,
    value TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS public.atlas_resources (
    id TEXT PRIMARY KEY,
    region TEXT NOT NULL,
    value TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Database ownership is separate from application identities.
ALTER TABLE public.atlas_fencing_state OWNER TO atlas_fencing_owner;
ALTER TABLE public.atlas_protected_records OWNER TO atlas_fencing_owner;
ALTER TABLE public.atlas_resources OWNER TO atlas_fencing_owner;
ALTER SEQUENCE public.atlas_protected_records_id_seq OWNER TO atlas_fencing_owner;

-- Lease identity receives no direct table access.
REVOKE ALL ON public.atlas_fencing_state FROM atlas_lease_role;

-- Trusted monotonic token advancement.
CREATE OR REPLACE FUNCTION public.atlas_advance_fencing_token(p_token BIGINT)
RETURNS BIGINT
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE current_token BIGINT;
BEGIN
    IF p_token <= 0 THEN
        RAISE EXCEPTION 'fencing token must be positive' USING ERRCODE = '22023';
    END IF;

    SELECT token INTO current_token
    FROM public.atlas_fencing_state WHERE id = 1 FOR UPDATE;

    IF p_token < current_token THEN
        RAISE EXCEPTION 'fencing token regression' USING ERRCODE = 'P0001';
    END IF;

    IF p_token > current_token THEN
        UPDATE public.atlas_fencing_state SET token = p_token WHERE id = 1;
        current_token := p_token;
    END IF;

    RETURN current_token;
END;
$$;

-- Remove direct application access to fencing state and protected writes.
REVOKE ALL ON public.atlas_fencing_state FROM PUBLIC, atlas_app_role;
REVOKE ALL ON public.atlas_protected_records FROM PUBLIC, atlas_app_role;
REVOKE ALL ON public.atlas_resources FROM PUBLIC, atlas_app_role;

-- Read-only resource access for the regional API.
GRANT SELECT ON public.atlas_resources TO atlas_app_role;

-- Trusted resource creation.
CREATE OR REPLACE FUNCTION public.atlas_create_resource(
    p_token BIGINT, p_id TEXT, p_region TEXT, p_value TEXT
) RETURNS VOID
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE current_token BIGINT;
BEGIN
    IF p_token <= 0 OR p_id IS NULL OR p_region IS NULL OR p_value IS NULL THEN
        RAISE EXCEPTION 'invalid resource arguments' USING ERRCODE = '22023';
    END IF;

    SELECT token INTO current_token
    FROM public.atlas_fencing_state WHERE id = 1 FOR SHARE;

    IF p_token <> current_token THEN
        RAISE EXCEPTION 'stale fencing token' USING ERRCODE = 'P0001';
    END IF;

    INSERT INTO public.atlas_resources(id, region, value)
    VALUES (p_id, p_region, p_value);
END;
$$;

-- Trusted resource update.
CREATE OR REPLACE FUNCTION public.atlas_update_resource(
    p_token BIGINT, p_id TEXT, p_region TEXT, p_value TEXT
) RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE current_token BIGINT;
BEGIN
    IF p_token <= 0 THEN
        RAISE EXCEPTION 'invalid fencing token' USING ERRCODE = '22023';
    END IF;

    SELECT token INTO current_token
    FROM public.atlas_fencing_state WHERE id = 1 FOR SHARE;

    IF p_token <> current_token THEN
        RAISE EXCEPTION 'stale fencing token' USING ERRCODE = 'P0001';
    END IF;

    UPDATE public.atlas_resources
    SET value = p_value, updated_at = now()
    WHERE id = p_id AND region = p_region;

    RETURN FOUND;
END;
$$;

-- Trusted resource deletion.
CREATE OR REPLACE FUNCTION public.atlas_delete_resource(
    p_token BIGINT, p_id TEXT, p_region TEXT
) RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE current_token BIGINT;
BEGIN
    IF p_token <= 0 THEN
        RAISE EXCEPTION 'invalid fencing token' USING ERRCODE = '22023';
    END IF;

    SELECT token INTO current_token
    FROM public.atlas_fencing_state WHERE id = 1 FOR SHARE;

    IF p_token <> current_token THEN
        RAISE EXCEPTION 'stale fencing token' USING ERRCODE = 'P0001';
    END IF;

    DELETE FROM public.atlas_resources
    WHERE id = p_id AND region = p_region;

    RETURN FOUND;
END;
$$;

-- Trusted protected-record insertion.
CREATE OR REPLACE FUNCTION public.atlas_insert_protected_record(
    p_token BIGINT, p_region TEXT, p_value TEXT
) RETURNS VOID
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE current_token BIGINT;
BEGIN
    IF p_token <= 0 THEN
        RAISE EXCEPTION 'invalid fencing token' USING ERRCODE = '22023';
    END IF;

    SELECT token INTO current_token
    FROM public.atlas_fencing_state WHERE id = 1 FOR SHARE;

    IF p_token <> current_token THEN
        RAISE EXCEPTION 'stale fencing token' USING ERRCODE = 'P0001';
    END IF;

    INSERT INTO public.atlas_protected_records(region, value)
    VALUES (p_region, p_value);
END;
$$;

ALTER FUNCTION public.atlas_advance_fencing_token(BIGINT) OWNER TO atlas_fencing_owner;
ALTER FUNCTION public.atlas_create_resource(BIGINT, TEXT, TEXT, TEXT) OWNER TO atlas_fencing_owner;
ALTER FUNCTION public.atlas_update_resource(BIGINT, TEXT, TEXT, TEXT) OWNER TO atlas_fencing_owner;
ALTER FUNCTION public.atlas_delete_resource(BIGINT, TEXT, TEXT) OWNER TO atlas_fencing_owner;
ALTER FUNCTION public.atlas_insert_protected_record(BIGINT, TEXT, TEXT) OWNER TO atlas_fencing_owner;

REVOKE ALL ON FUNCTION public.atlas_advance_fencing_token(BIGINT) FROM PUBLIC;
REVOKE ALL ON FUNCTION public.atlas_create_resource(BIGINT, TEXT, TEXT, TEXT) FROM PUBLIC;
REVOKE ALL ON FUNCTION public.atlas_update_resource(BIGINT, TEXT, TEXT, TEXT) FROM PUBLIC;
REVOKE ALL ON FUNCTION public.atlas_delete_resource(BIGINT, TEXT, TEXT) FROM PUBLIC;
REVOKE ALL ON FUNCTION public.atlas_insert_protected_record(BIGINT, TEXT, TEXT) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.atlas_advance_fencing_token(BIGINT) TO atlas_lease_role;
GRANT EXECUTE ON FUNCTION public.atlas_create_resource(BIGINT, TEXT, TEXT, TEXT) TO atlas_app_role;
GRANT EXECUTE ON FUNCTION public.atlas_update_resource(BIGINT, TEXT, TEXT, TEXT) TO atlas_app_role;
GRANT EXECUTE ON FUNCTION public.atlas_delete_resource(BIGINT, TEXT, TEXT) TO atlas_app_role;
GRANT EXECUTE ON FUNCTION public.atlas_insert_protected_record(BIGINT, TEXT, TEXT) TO atlas_app_role;

-- Attach existing login identities to their capability roles.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'atlas_app') THEN
        GRANT atlas_app_role TO atlas_app;
    END IF;
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'atlas_lease') THEN
        GRANT atlas_lease_role TO atlas_lease;
    END IF;
END
$$;

COMMIT;
