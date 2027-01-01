CREATE TABLE tenant_shift (
    id            SERIAL PRIMARY KEY,
    tenant_id     INTEGER     NOT NULL,
    department_id INTEGER     NOT NULL
        REFERENCES department_master (id) ON DELETE RESTRICT,
    shift_name    VARCHAR(50) NOT NULL,
    created_by    INTEGER,
    updated_by    INTEGER,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_tenant_shift_name
        UNIQUE (tenant_id, department_id, shift_name)
);

CREATE TABLE shift_timing (
    id              SERIAL PRIMARY KEY,
    tenant_shift_id INTEGER     NOT NULL UNIQUE
        REFERENCES tenant_shift (id) ON DELETE CASCADE,
    shift_start     TIME        NOT NULL,
    shift_end       TIME        NOT NULL,
    created_by      INTEGER,
    updated_by      INTEGER,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (shift_start <> shift_end)
);

CREATE INDEX idx_tenant_shift_department_id
    ON tenant_shift (department_id);

CREATE TRIGGER trg_update_tenant_shift_updated_at
BEFORE UPDATE ON tenant_shift
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_update_shift_timing_updated_at
BEFORE UPDATE ON shift_timing
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();