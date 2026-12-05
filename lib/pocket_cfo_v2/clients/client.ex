defmodule PocketCfoV2.Clients.Client do
  @moduledoc """
  A client the company invoices (v1 §4.2 "Recipient").

  `user_id` (the company) and `number` are set by `PocketCfoV2.Clients`, never cast.
  `email` is the contact address and later the portal login, unique per company;
  `billing_email` is where invoices go and may be shared between clients.
  """
  use Ecto.Schema
  import Ecto.Changeset

  alias PocketCfoV2.Clients.{Countries, Languages}

  @email_format ~r/^[^@,;\s]+@[^@,;\s]+\.[^@,;\s]+$/
  @max_payment_terms_days 365

  @required [
    :legal_name,
    :address_line1,
    :postal_code,
    :city,
    :country_code,
    :language,
    :payment_terms_days,
    :email
  ]
  @optional [:address_line2, :billing_email, :tax_id, :vat_id, :print_second_language]

  @primary_key {:id, :binary_id, autogenerate: true}
  @foreign_key_type :id

  schema "clients" do
    # Not cast: `Clients.create_client/2` sets it to the company's highest number + 1.
    field :number, :integer
    field :legal_name, :string
    field :address_line1, :string
    field :address_line2, :string
    field :postal_code, :string
    field :city, :string
    field :country_code, :string
    field :language, :string, default: "en"
    # Whether invoices also print the company's second language (none set: nothing to print).
    field :print_second_language, :boolean, default: true
    field :payment_terms_days, :integer, default: 30
    field :email, :string
    field :billing_email, :string
    field :tax_id, :string
    field :vat_id, :string

    belongs_to :user, PocketCfoV2.Accounts.User

    timestamps(type: :utc_datetime)
  end

  @doc """
  Changeset for the client form. Trims text, upper-cases codes and tax/VAT ids, and validates as
  v1 §7 "Recipients".
  """
  def changeset(client, attrs) do
    client
    |> cast(attrs, @required ++ @optional)
    |> update_change(:country_code, &String.upcase/1)
    |> normalize_ids([:tax_id, :vat_id])
    |> trim([:legal_name, :address_line1, :address_line2, :postal_code, :city])
    |> trim([:email, :billing_email])
    |> validate_required(@required)
    |> validate_length(:legal_name, max: 200)
    |> validate_inclusion(:country_code, Countries.codes(), message: "pick a country")
    |> validate_inclusion(:language, Languages.codes(), message: "pick a language")
    |> validate_number(:payment_terms_days,
      greater_than_or_equal_to: 0,
      less_than_or_equal_to: @max_payment_terms_days
    )
    |> validate_format(:email, @email_format, message: "must be one email address")
    |> validate_format(:billing_email, @email_format, message: "must be one email address")
    |> unsafe_validate_unique([:user_id, :email], PocketCfoV2.Repo,
      error_key: :email,
      message: "another client already uses this email"
    )
    |> unique_constraint([:user_id, :email],
      name: :clients_user_id_email_index,
      error_key: :email,
      message: "another client already uses this email"
    )
    |> unique_constraint([:user_id, :number], name: :clients_user_id_number_index)
    |> check_constraint(:payment_terms_days, name: :payment_terms_in_range)
  end

  defp trim(changeset, fields) do
    Enum.reduce(fields, changeset, fn field, acc -> update_change(acc, field, &String.trim/1) end)
  end

  defp normalize_ids(changeset, fields) do
    Enum.reduce(fields, changeset, fn field, acc ->
      update_change(acc, field, &(&1 |> String.trim() |> String.upcase()))
    end)
  end
end
