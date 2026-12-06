defmodule PocketCfoV2.Repo.Migrations.RemoveClientNumber do
  @moduledoc """
  Clients no longer have a number: it said nothing useful to the owner. Dropping the
  column also drops the `(user_id, number)` unique index and the `number_positive`
  check that use it.
  """
  use Ecto.Migration

  def up do
    alter table(:clients) do
      remove :number
    end
  end

  def down do
    alter table(:clients) do
      add :number, :integer
    end
  end
end
