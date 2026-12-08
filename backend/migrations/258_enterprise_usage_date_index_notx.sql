CREATE INDEX CONCURRENTLY IF NOT EXISTS enterprise_usage_charges_date_idx
    ON enterprise_usage_charges (enterprise_id, created_at DESC, id DESC);
