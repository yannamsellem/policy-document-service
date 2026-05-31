CREATE TABLE IF NOT EXISTS policies (
  id text primary key,
  product_name text not null,
  customer_email text not null,
  coverage_duration_months int not null,
  status smallint not null,

  created_at timestamptz not null default current_timestamp,
  updated_at timestamptz not null default current_timestamp,
  deleted_at timestamptz
);

CREATE INDEX IF NOT EXISTS policies_delete_at_idx ON policies (deleted_at);
