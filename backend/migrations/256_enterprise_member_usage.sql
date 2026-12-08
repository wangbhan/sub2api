ALTER TABLE enterprise_usage_charges ADD COLUMN tokens BIGINT CHECK (tokens >= 0);

UPDATE enterprise_usage_charges c
SET tokens = GREATEST(u.input_tokens, 0)::BIGINT + GREATEST(u.output_tokens, 0)
           + GREATEST(u.cache_creation_tokens, 0) + GREATEST(u.cache_read_tokens, 0)
FROM usage_logs u
WHERE u.api_key_id = c.api_key_id AND u.request_id = c.request_id;
