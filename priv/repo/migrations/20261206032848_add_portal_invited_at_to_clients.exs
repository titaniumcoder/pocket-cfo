defmodule PocketCfoV2.Repo.Migrations.AddPortalInvitedAtToClients do
  use Ecto.Migration

  def up do
    alter table(:clients) do
      add :portal_invited_at, :utc_datetime
    end
  end

  def down do
    alter table(:clients) do
      remove :portal_invited_at
    end
  end
end
