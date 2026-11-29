ALTER TABLE alert_rules
  DROP COLUMN IF EXISTS smtp_to,
  DROP COLUMN IF EXISTS smtp_pass_enc,
  DROP COLUMN IF EXISTS smtp_user,
  DROP COLUMN IF EXISTS smtp_port,
  DROP COLUMN IF EXISTS smtp_host;
