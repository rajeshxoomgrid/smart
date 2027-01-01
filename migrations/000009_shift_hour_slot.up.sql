BEGIN;

CREATE TABLE IF NOT EXISTS shift_hour_slot (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT      NOT NULL,
    shift_timing_id BIGINT      NOT NULL,
    slot_start      TIME        NOT NULL,
    slot_end        TIME        NOT NULL,
    slot_index      INTEGER     NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_shift_hour_slot_tenant
        FOREIGN KEY (tenant_id) REFERENCES tenant (id) ON DELETE CASCADE,
    CONSTRAINT fk_shift_hour_slot_timing
        FOREIGN KEY (shift_timing_id) REFERENCES shift_timing (id) ON DELETE CASCADE,
    CONSTRAINT chk_shift_hour_slot_time
        CHECK (slot_start <> slot_end),
    CONSTRAINT chk_shift_hour_slot_index
        CHECK (slot_index > 0),
    CONSTRAINT uq_shift_hour_slot
        UNIQUE (shift_timing_id, slot_index),
    CONSTRAINT uq_shift_hour_slot_start
        UNIQUE (shift_timing_id, slot_start)
);

CREATE INDEX IF NOT EXISTS idx_shift_hour_slot_tenant
    ON shift_hour_slot (tenant_id);

-- Generate hourly slots from shift_timing (handles night shifts)
INSERT INTO shift_hour_slot
    (tenant_id, shift_timing_id, slot_start, slot_end, slot_index)
SELECT ts.tenant_id,
       st.id,
       st.shift_start + make_interval(hours => g.n - 1),
       st.shift_start + make_interval(hours => g.n),
       g.n
FROM shift_timing st
JOIN tenant_shift ts ON ts.id = st.tenant_shift_id
CROSS JOIN LATERAL generate_series(
    1,
    (EXTRACT(EPOCH FROM (st.shift_end - st.shift_start))::INTEGER + 86400)
        % 86400 / 3600
) AS g(n)
ON CONFLICT DO NOTHING;

COMMIT;