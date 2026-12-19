-- Append-only upstream accounting; existing bills and pricing remain untouched.
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS cost_source_fingerprint text;
CREATE TABLE IF NOT EXISTS upstream_cost_sources (
 id bigserial PRIMARY KEY,
 fingerprint text NOT NULL UNIQUE,
 origin text NOT NULL,
 config jsonb NOT NULL DEFAULT '{"enabled":true,"external_shared":false,"timezone":"Asia/Shanghai","quota_per_unit":null}',
 baseline jsonb,
 observation jsonb,
 tracking_started_at timestamptz,
 status text NOT NULL DEFAULT 'uninitialized',
 last_error text NOT NULL DEFAULT '',
 next_at timestamptz NOT NULL DEFAULT now(),
 retry_not_before timestamptz,
 fresh_until timestamptz,
 failure_count integer NOT NULL DEFAULT 0,
 lease_token text,
 lease_until timestamptz,
 revision bigint NOT NULL DEFAULT 0,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS upstream_cost_bindings (
 id bigserial PRIMARY KEY,
 source_id bigint NOT NULL REFERENCES upstream_cost_sources(id),
 account_id bigint NOT NULL,
 valid_from timestamptz NOT NULL DEFAULT now(),
 valid_until timestamptz,
 enabled boolean NOT NULL DEFAULT true
);
CREATE UNIQUE INDEX IF NOT EXISTS upstream_cost_active_account ON upstream_cost_bindings(account_id) WHERE valid_until IS NULL;
CREATE INDEX IF NOT EXISTS upstream_cost_bindings_source ON upstream_cost_bindings(source_id,account_id);
CREATE INDEX IF NOT EXISTS upstream_cost_due ON upstream_cost_sources(next_at,id);
CREATE TABLE IF NOT EXISTS upstream_cost_snapshots (
 id bigserial PRIMARY KEY,
 source_id bigint NOT NULL REFERENCES upstream_cost_sources(id),
 observed_at timestamptz NOT NULL,
 data jsonb,
 status text NOT NULL,
 error_code text NOT NULL DEFAULT '',
 UNIQUE(source_id,observed_at)
);
CREATE TABLE IF NOT EXISTS upstream_cost_periods (
 id bigserial PRIMARY KEY,
 source_id bigint NOT NULL REFERENCES upstream_cost_sources(id),
 start_at timestamptz NOT NULL,
 end_at timestamptz NOT NULL,
 cost numeric(30,12),
 income numeric(30,12) NOT NULL DEFAULT 0,
 status text NOT NULL,
 basis text NOT NULL,
 revision bigint NOT NULL DEFAULT 1,
 updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK(end_at > start_at),
 UNIQUE(source_id,start_at,end_at)
);
CREATE INDEX IF NOT EXISTS upstream_cost_periods_range ON upstream_cost_periods(source_id,start_at,end_at) WHERE status <> 'superseded';
CREATE TABLE IF NOT EXISTS upstream_cost_period_revisions (
 id bigserial PRIMARY KEY,
 period_id bigint NOT NULL REFERENCES upstream_cost_periods(id),
 previous_cost numeric(30,12),
 previous_income numeric(30,12),
 previous_status text NOT NULL,
 reason text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS upstream_cost_dirty_days (
 fingerprint text NOT NULL,
 day date NOT NULL,
 PRIMARY KEY(fingerprint,day)
);
-- Minimal financial projection survives request-log retention. Deletes of raw
-- logs are not refunds; explicit amount updates are reflected and audited.
CREATE TABLE IF NOT EXISTS upstream_cost_income (
 usage_id bigint PRIMARY KEY,
 fingerprint text NOT NULL,
 created_at timestamptz NOT NULL,
 income numeric(30,12) NOT NULL,
 estimate numeric(30,12) NOT NULL
);
CREATE INDEX IF NOT EXISTS upstream_cost_income_range ON upstream_cost_income(fingerprint,created_at);
CREATE TABLE IF NOT EXISTS upstream_cost_income_daily (
 fingerprint text NOT NULL,
 day date NOT NULL,
 income numeric(30,12) NOT NULL,
 estimate numeric(30,12) NOT NULL,
 PRIMARY KEY(fingerprint,day)
);
CREATE OR REPLACE FUNCTION mark_upstream_cost_income_dirty() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP = 'DELETE' THEN RETURN NULL; END IF;
 IF TG_OP = 'UPDATE' AND OLD.cost_source_fingerprint IS NOT NULL THEN
  INSERT INTO upstream_cost_dirty_days VALUES(OLD.cost_source_fingerprint,(OLD.created_at AT TIME ZONE 'UTC')::date) ON CONFLICT DO NOTHING;
 END IF;
 IF NEW.cost_source_fingerprint IS NOT NULL THEN
  INSERT INTO upstream_cost_income(usage_id,fingerprint,created_at,income,estimate)
  VALUES(NEW.id,NEW.cost_source_fingerprint,NEW.created_at,NEW.actual_cost,COALESCE(NEW.account_stats_cost,NEW.total_cost))
  ON CONFLICT(usage_id) DO UPDATE SET fingerprint=EXCLUDED.fingerprint,created_at=EXCLUDED.created_at,income=EXCLUDED.income,estimate=EXCLUDED.estimate;
  INSERT INTO upstream_cost_dirty_days VALUES(NEW.cost_source_fingerprint,(NEW.created_at AT TIME ZONE 'UTC')::date) ON CONFLICT DO NOTHING;
 END IF;
 RETURN NULL;
END $$;

DROP TRIGGER IF EXISTS usage_upstream_cost_dirty ON usage_logs;
CREATE TRIGGER usage_upstream_cost_dirty AFTER INSERT OR UPDATE OF actual_cost,total_cost,account_stats_cost,cost_source_fingerprint,created_at OR DELETE ON usage_logs FOR EACH ROW EXECUTE FUNCTION mark_upstream_cost_income_dirty();

ALTER TABLE batch_image_jobs ADD COLUMN IF NOT EXISTS cost_source_fingerprint text;
