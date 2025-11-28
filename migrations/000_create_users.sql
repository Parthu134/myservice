CREATE TABLE IF NOT EXISTS users (
  id bigserial primary key,
  name varchar(255) not null,
  email varchar(255) unique not null,
  created_at timestamptz default now(),
  updated_at timestamptz default now()
);
