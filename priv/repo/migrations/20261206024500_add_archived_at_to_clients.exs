defmodule PocketCfoV2.Repo.Migrations.AddArchivedAtToClients do
  use Ecto.Migration

  def change do
    alter table(:clients) do
      add :archived_at, :utc_datetime
    end

    # The list asks for one company's active (or archived) clients by name; this index
    # answers it in order. Its leading user_id also serves every other lookup by company,
    # so it replaces the plain user_id index.
    drop index(:clients, [:user_id])

    create index(:clients, [:user_id, :archived_at, "lower(legal_name)", :inserted_at],
             name: :clients_user_id_archived_at_name_index
           )
  end
end
