defmodule PocketCfoV2.Repo.Migrations.AddEmailIndexToClients do
  use Ecto.Migration

  def up do
    create index(:clients, [:email])
  end

  def down do
    drop index(:clients, [:email])
  end
end
