ALTER TABLE enterprise_usage_charges
    ADD COLUMN group_id BIGINT,
    ADD COLUMN inbound_endpoint TEXT;

UPDATE enterprise_usage_charges c
SET group_id = u.group_id,
    inbound_endpoint = u.inbound_endpoint
FROM usage_logs u
WHERE u.api_key_id = c.api_key_id
  AND u.request_id = c.request_id
  AND u.user_id = c.actor_user_id
  AND NOT c.is_demo;
