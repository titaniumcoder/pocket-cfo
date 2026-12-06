defmodule PocketCfoV2.Portal.ClientToken do
  @moduledoc """
  Tokens that let a client into their portal, like `PocketCfoV2.Accounts.UserToken`
  for owners.

  - `"invite"`: the link in the invitation mail. Stored hashed, valid for 7 days and
    only while the contact email is still the one it was sent to. Signing in marks it
    used; it keeps working for 5 more minutes (a double click, a lost cookie), then
    no longer.
  - `"session"`: a signed-in client's session, valid for 14 days.

  Both only work while the client's portal is on and the client is not archived.
  """
  use Ecto.Schema
  import Ecto.Query

  alias PocketCfoV2.Clients.Client
  alias PocketCfoV2.Portal.ClientToken

  @hash_algorithm :sha256
  @rand_size 32
  @invite_validity_in_days 7
  @invite_grace_in_minutes 5
  @session_validity_in_days 14

  @primary_key {:id, :binary_id, autogenerate: true}
  @foreign_key_type :binary_id

  schema "client_tokens" do
    field :token, :binary
    field :context, :string
    field :sent_to, :string
    field :used_at, :utc_datetime
    belongs_to :client, Client

    timestamps(type: :utc_datetime, updated_at: false)
  end

  @doc """
  An invitation token: the url-safe string for the mail and the hashed struct to store.
  """
  def build_invite_token(%Client{} = client) do
    token = :crypto.strong_rand_bytes(@rand_size)

    {Base.url_encode64(token, padding: false),
     %ClientToken{
       token: :crypto.hash(@hash_algorithm, token),
       context: "invite",
       sent_to: client.email,
       client_id: client.id
     }}
  end

  @doc """
  The query for a valid invitation token, returning `{client, token}`, or `:error` when
  the string is not a token at all.
  """
  def verify_invite_token_query(token) do
    case Base.url_decode64(token, padding: false) do
      {:ok, decoded} ->
        hashed = :crypto.hash(@hash_algorithm, decoded)

        query =
          from t in ClientToken,
            join: c in assoc(t, :client),
            where: t.token == ^hashed and t.context == "invite",
            where: t.inserted_at > ago(@invite_validity_in_days, "day"),
            where: is_nil(t.used_at) or t.used_at > ago(@invite_grace_in_minutes, "minute"),
            where: t.sent_to == c.email,
            where: not is_nil(c.portal_invited_at) and is_nil(c.archived_at),
            select: {c, t}

        {:ok, query}

      :error ->
        :error
    end
  end

  @doc """
  A session token: random bytes kept in the signed session cookie, so not hashed.
  """
  def build_session_token(%Client{} = client) do
    token = :crypto.strong_rand_bytes(@rand_size)
    {token, %ClientToken{token: token, context: "session", client_id: client.id}}
  end

  @doc """
  The query for the client behind a valid session token.
  """
  def verify_session_token_query(token) do
    from t in ClientToken,
      join: c in assoc(t, :client),
      where: t.token == ^token and t.context == "session",
      where: t.inserted_at > ago(@session_validity_in_days, "day"),
      where: not is_nil(c.portal_invited_at) and is_nil(c.archived_at),
      select: c
  end

  @doc "All of a client's tokens in the given contexts."
  def by_client_and_contexts_query(%Client{id: id}, contexts) do
    from t in ClientToken, where: t.client_id == ^id and t.context in ^contexts
  end
end
