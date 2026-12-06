defmodule PocketCfoV2.Repo.Migrations.ConvertIdsToUuid do
  @moduledoc """
  Users, login tokens and connected logins move from counting ids to random UUIDs, the
  same as clients. Production already holds rows, so the tables are converted in place:
  every `user_id` (tokens, connected logins, clients) is rewritten to the user's new id
  in this one transaction, and nobody is signed out.

  There is no way back: the integer ids are gone afterwards.
  """
  use Ecto.Migration

  @children ~w(users_tokens user_identities clients)

  def up do
    # 1. Every user gets its new id next to the old one.
    execute "ALTER TABLE users ADD COLUMN uuid uuid NOT NULL DEFAULT gen_random_uuid()"

    # 2. Every row pointing at a user gets the user's new id. Dropping the old column
    #    also drops its foreign key and the indexes that use it (recreated below).
    for table <- @children do
      execute "ALTER TABLE #{table} ADD COLUMN user_uuid uuid"
      execute "UPDATE #{table} AS c SET user_uuid = u.uuid FROM users AS u WHERE c.user_id = u.id"
      execute "ALTER TABLE #{table} DROP COLUMN user_id"
      execute "ALTER TABLE #{table} RENAME COLUMN user_uuid TO user_id"
      execute "ALTER TABLE #{table} ALTER COLUMN user_id SET NOT NULL"
    end

    # 3. The new id becomes the users' primary key. Ecto generates ids from now on.
    execute "ALTER TABLE users DROP COLUMN id"
    execute "ALTER TABLE users RENAME COLUMN uuid TO id"
    execute "ALTER TABLE users ALTER COLUMN id DROP DEFAULT"
    execute "ALTER TABLE users ADD PRIMARY KEY (id)"

    # 4. Tokens and connected logins get new ids of their own; nothing points at them.
    for table <- ~w(users_tokens user_identities) do
      execute "ALTER TABLE #{table} DROP COLUMN id"
      execute "ALTER TABLE #{table} ADD COLUMN id uuid NOT NULL DEFAULT gen_random_uuid()"
      execute "ALTER TABLE #{table} ALTER COLUMN id DROP DEFAULT"
      execute "ALTER TABLE #{table} ADD PRIMARY KEY (id)"
    end

    # 5. Foreign keys and indexes back, as the first migrations made them.
    for table <- @children do
      execute """
      ALTER TABLE #{table}
        ADD CONSTRAINT #{table}_user_id_fkey
        FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
      """

      create index(table, [:user_id])
    end

    create unique_index(:clients, [:user_id, :number])
    create unique_index(:clients, [:user_id, :email])
  end

  def down do
    raise Ecto.MigrationError,
          "ConvertIdsToUuid cannot be rolled back: the integer ids no longer exist"
  end
end
