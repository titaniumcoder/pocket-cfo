defmodule PocketCfoV2.Accounts.UserIdentity do
  @moduledoc """
  An external login (OAuth provider account) linked to a user.

  `provider` is the provider key as a string (`"github"`), `provider_uid` the
  provider's stable user id, and `login` the human handle (GitHub username).
  """
  use Ecto.Schema
  import Ecto.Changeset

  @primary_key {:id, :binary_id, autogenerate: true}
  @foreign_key_type :binary_id

  schema "user_identities" do
    field :provider, :string
    field :provider_uid, :string
    field :login, :string

    belongs_to :user, PocketCfoV2.Accounts.User

    timestamps(type: :utc_datetime)
  end

  @doc """
  Changeset for creating or refreshing an identity. `user_id` is set by the
  caller, never cast.
  """
  def changeset(identity, attrs) do
    identity
    |> cast(attrs, [:provider, :provider_uid, :login])
    |> validate_required([:provider, :provider_uid])
    |> unique_constraint([:provider, :provider_uid])
  end
end
