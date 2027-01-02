-- name: AddCompany :one
insert into companies (name) values ($1) returning *;

-- name: CompaniesByName :many
select * from companies where name = $1 order by id;

-- name: AddUser :execrows
insert into users (workos_id, email, first_name, last_name, avatar_url)
values (@workos_id, @email, nullif(@first_name::text, ''), nullif(@last_name::text, ''), nullif(@avatar_url::text, ''))
on conflict (workos_id) do nothing;

-- name: UserByWorkOSID :one
select * from users where workos_id = $1;
