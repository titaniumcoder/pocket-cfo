-- +goose Up
insert into companies (id, name) values
  ('00000000-0000-7000-8000-00000000000a', 'Acme'),
  ('00000000-0000-7000-8000-00000000000b', 'Globex')
on conflict (id) do nothing;
