-- name: AddCompany :one
insert into companies (name) values ($1) returning *;

-- name: CompaniesByName :many
select * from companies where name = $1 order by id;

-- name: AddUser :one
insert into users (workos_id, email, name) values ($1, $2, $3) returning *;

-- name: UserByWorkOSID :one
select * from users where workos_id = $1;
