CREATE TABLE IF NOT EXISTS idempotency_keys (
  key text primary key,
  request_hash text not null,
  status smallint not null,
  response_code int,
  response_body jsonb,

  created_at timestamptz not null default current_timestamp,
  updated_at timestamptz not null default current_timestamp
);
