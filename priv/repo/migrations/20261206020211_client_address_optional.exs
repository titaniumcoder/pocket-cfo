defmodule PocketCfoV2.Repo.Migrations.ClientAddressOptional do
  use Ecto.Migration

  def change do
    alter table(:clients) do
      modify :address_line1, :string, null: true, from: {:string, null: false}
      modify :postal_code, :string, null: true, from: {:string, null: false}
    end
  end
end
