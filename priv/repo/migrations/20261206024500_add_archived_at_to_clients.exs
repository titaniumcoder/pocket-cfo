defmodule PocketCfoV2.Repo.Migrations.AddArchivedAtToClients do
  use Ecto.Migration

  # The list asks for one company's active (or archived) clients by name. The new index
  # starts with user_id, so it also serves every other lookup by company and replaces the
  # plain user_id index.
  def up do
    alter table(:clients) do
      add :archived_at, :utc_datetime
    end

    drop index(:clients, [:user_id])

    create index(:clients, [:user_id, :archived_at, "lower(legal_name)", :inserted_at],
             name: :clients_user_id_archived_at_name_index
           )
  end

  def down do
    drop index(:clients, [:user_id, :archived_at, "lower(legal_name)", :inserted_at],
           name: :clients_user_id_archived_at_name_index
         )

    create index(:clients, [:user_id])

    alter table(:clients) do
      remove :archived_at
    end
  end
end
