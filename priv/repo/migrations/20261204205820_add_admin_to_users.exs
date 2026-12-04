defmodule PocketCfoV2.Repo.Migrations.AddAdminToUsers do
  use Ecto.Migration

  def change do
    alter table(:users) do
      # Admins see operator tools such as LiveDashboard. Set by seeds (owner)
      # or PocketCfoV2.Release.make_admin/1, never through a form.
      add :admin, :boolean, null: false, default: false
    end
  end
end
