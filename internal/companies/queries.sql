-- name: AddCompany :one
insert into companies (name) values ($1) returning *;

-- name: CompaniesByName :many
select * from companies where name = $1 order by id;

-- name: AddUser :execrows
insert into users (workos_id, email) values ($1, $2)
on conflict (workos_id) do nothing;

-- name: SaveLogin :exec
update users
set email = @email, avatar_url = nullif(@avatar_url::text, ''), last_login_at = @at::timestamptz
where workos_id = @workos_id;

-- name: UserByWorkOSID :one
select * from users where workos_id = $1;
