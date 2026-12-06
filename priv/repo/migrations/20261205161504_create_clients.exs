defmodule PocketCfoV2.Repo.Migrations.CreateClients do
  use Ecto.Migration

  def change do
    create table(:clients, primary_key: false) do
      add :id, :binary_id, primary_key: true
      add :user_id, references(:users, type: :binary_id, on_delete: :delete_all), null: false
      add :number, :integer, null: false
      add :legal_name, :string, null: false
      add :address_line1, :string, null: false
      add :address_line2, :string
      add :postal_code, :string, null: false
      add :city, :string, null: false
      add :country_code, :string, size: 2, null: false
      add :language, :string, size: 2, null: false
      add :payment_terms_days, :integer, null: false, default: 30
      add :email, :citext, null: false
      add :billing_email, :string
      add :tax_id, :string
      add :vat_id, :string

      timestamps(type: :utc_datetime)
    end

    create index(:clients, [:user_id])
    create unique_index(:clients, [:user_id, :number])
    create unique_index(:clients, [:user_id, :email])

    create constraint(:clients, :number_positive, check: "number >= 1")

    create constraint(:clients, :payment_terms_in_range,
             check: "payment_terms_days >= 0 AND payment_terms_days <= 365"
           )
  end
end
