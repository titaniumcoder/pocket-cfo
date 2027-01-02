-- +goose Up
grant usage on schema public to pocketcfo_app;

create table companies (
  id uuid primary key default uuidv7(),
  name text not null check (btrim(name) <> ''),
  created_at timestamptz not null default now()
);

create table users (
  id uuid primary key default uuidv7(),
  workos_id text not null unique,
  email text not null,
  first_name text,
  last_name text,
  avatar_url text,
  last_login_at timestamptz,
  created_at timestamptz not null default now()
);

grant select, insert, update on companies, users to pocketcfo_app;
