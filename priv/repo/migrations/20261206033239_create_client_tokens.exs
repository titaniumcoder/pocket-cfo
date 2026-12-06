defmodule PocketCfoV2.Repo.Migrations.CreateClientTokens do
  use Ecto.Migration

  def up do
    create table(:client_tokens, primary_key: false) do
      add :id, :binary_id, primary_key: true
      add :client_id, references(:clients, type: :binary_id, on_delete: :delete_all), null: false
      add :token, :binary, null: false
      add :context, :string, null: false
      add :sent_to, :citext
      add :used_at, :utc_datetime

      timestamps(type: :utc_datetime, updated_at: false)
    end

    create index(:client_tokens, [:client_id])
    create unique_index(:client_tokens, [:context, :token])
  end

  def down do
    drop table(:client_tokens)
  end
end
