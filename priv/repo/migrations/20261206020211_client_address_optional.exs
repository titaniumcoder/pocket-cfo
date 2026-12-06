defmodule PocketCfoV2.Repo.Migrations.ClientAddressOptional do
  use Ecto.Migration

  def change do
    alter table(:clients) do
      modify :address_line1, :string, null: true, from: {:string, null: false}
      modify :postal_code, :string, null: true, from: {:string, null: false}
      modify :city, :string, null: true, from: {:string, null: false}
      modify :country_code, :string, size: 2, null: true, from: {:string, size: 2, null: false}
    end
  end
end
