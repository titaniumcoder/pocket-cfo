defmodule PocketCfoV2.Accounts.User do
  @moduledoc """
  A person who signs in: by mailed magic link, or by a connected login such as
  GitHub (`PocketCfoV2.Accounts.UserIdentity`). `admin` is never cast.
  """
  use PocketCfoV2.Schema
  import Ecto.Changeset

  schema "users" do
    field :email, :string
    field :name, :string
    field :avatar_url, :string
    field :confirmed_at, :utc_datetime
    # Never cast: set only by seeds (Accounts.set_admin/2).
    field :admin, :boolean, default: false
    field :authenticated_at, :utc_datetime, virtual: true

    has_many :identities, PocketCfoV2.Accounts.UserIdentity

    timestamps()
  end

  @doc """
  A user changeset for registering or changing the email.

  It requires the email to change otherwise an error is added.

  ## Options

    * `:validate_unique` - Set to false if you don't want to validate the
      uniqueness of the email, useful when displaying live validations.
      Defaults to `true`.
  """
  def email_changeset(user, attrs, opts \\ []) do
    user
    |> cast(attrs, [:email])
    |> validate_email(opts)
  end

  defp validate_email(changeset, opts) do
    changeset =
      changeset
      |> validate_required([:email])
      |> validate_format(:email, ~r/^[^@,;\s]+@[^@,;\s]+$/,
        message: "must have the @ sign and no spaces"
      )
      |> validate_length(:email, max: 160)

    if Keyword.get(opts, :validate_unique, true) do
      changeset
      |> unsafe_validate_unique(:email, PocketCfoV2.Repo)
      |> unique_constraint(:email)
      |> validate_email_changed()
    else
      changeset
    end
  end

  defp validate_email_changed(changeset) do
    if get_field(changeset, :email) && get_change(changeset, :email) == nil do
      add_error(changeset, :email, "did not change")
    else
      changeset
    end
  end

  @doc """
  A changeset for the profile fields an identity provider reports
  (name and avatar). The email is handled by `email_changeset/3`.
  """
  def profile_changeset(user, attrs) do
    user
    |> cast(attrs, [:name, :avatar_url])
    |> validate_length(:name, max: 160)
    |> validate_length(:avatar_url, max: 2048)
  end

  @doc """
  Confirms the account by setting `confirmed_at`.
  """
  def confirm_changeset(user) do
    now = DateTime.utc_now(:second)
    change(user, confirmed_at: now)
  end
end
