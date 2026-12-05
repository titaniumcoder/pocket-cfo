defmodule PocketCfoV2.Clients.Client do
  @moduledoc """
  A client the company invoices (v1 §4.2 "Recipient").

  `user_id` (the company) and `number` are set by `PocketCfoV2.Clients`, never cast.
  `email` is the contact address and later the portal login, unique per company;
  `billing_email` is where invoices go and may be shared between clients.
  `second_language` is `"company"` (use the company's choice), `"none"`, or a language.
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
    :email,
    :second_language
  ]
  @optional [:address_line2, :billing_email, :tax_id, :vat_id]

  schema "clients" do
    field :number, :integer
    field :legal_name, :string
    field :address_line1, :string
    field :address_line2, :string
    field :postal_code, :string
    field :city, :string
    field :country_code, :string
    field :language, :string
    field :payment_terms_days, :integer, default: 30
    field :email, :string
    field :billing_email, :string
    field :tax_id, :string
    field :vat_id, :string
    field :second_language, :string, default: "company"

    belongs_to :user, PocketCfoV2.Accounts.User

    timestamps(type: :utc_datetime)
  end

  def second_language_choices, do: ["company", "none" | Languages.codes()]

  @doc """
  Changeset for the client form. Trims text, upper-cases codes, and validates as
  v1 §7 "Recipients".
  """
  def changeset(client, attrs) do
    client
    |> cast(attrs, @required ++ @optional)
    |> update_change(:country_code, &String.upcase/1)
    |> update_change(:vat_id, &normalize_id/1)
    |> update_change(:tax_id, &String.trim/1)
    |> trim([:legal_name, :address_line1, :address_line2, :postal_code, :city])
    |> trim([:email, :billing_email])
    |> validate_required(@required)
    |> validate_length(:legal_name, max: 200)
    |> validate_inclusion(:country_code, Countries.codes(), message: "pick a country")
    |> validate_inclusion(:language, Languages.codes(), message: "pick a language")
    |> validate_inclusion(:second_language, second_language_choices())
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

  defp normalize_id(id), do: id |> String.trim() |> String.upcase()
end
