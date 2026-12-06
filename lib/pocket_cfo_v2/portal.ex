defmodule PocketCfoV2.Portal do
  @moduledoc """
  A client's way into their portal: the invitation link and the client-only session.

  Unlike `PocketCfoV2.Clients`, these functions start from a token, not from an
  owner's `%Scope{}`: the person using them is the client. A token only ever reaches
  its own client.
  """

  import Ecto.Query, warn: false

  alias PocketCfoV2.Clients.{Client, ClientNotifier}
  alias PocketCfoV2.Portal.ClientToken
  alias PocketCfoV2.Repo

  @doc """
  A new invitation token for the client, replacing any earlier one. Returns the string
  for the mail link.
  """
  def create_invite_token(%Client{} = client) do
    {encoded, token} = ClientToken.build_invite_token(client)

    {:ok, _} =
      Repo.transact(fn ->
        Repo.delete_all(ClientToken.by_client_and_contexts_query(client, ["invite"]))
        Repo.insert(token)
      end)

    encoded
  end

  @doc """
  The client an invitation token signs in, or `nil` when it is unknown, older than 14
  days, replaced by a newer invitation, sent to an old email, or the portal is off.
  Opening the link does not use it up.
  """
  def get_client_by_invite_token(token) when is_binary(token) do
    case fetch_invite(token) do
      {client, _row} -> client
      nil -> nil
    end
  end

  defp fetch_invite(token) do
    case ClientToken.verify_invite_token_query(token) do
      {:ok, query} -> Repo.one(query)
      :error -> nil
    end
  end

  @doc """
  Mails a new sign-in link to every client with this contact email whose portal is on
  and who is not archived: one mail per company, since the address is unique per
  company only. A client who got a link in the last minute gets none. Always `:ok`, so
  the caller cannot tell whether the address belongs to a client.
  """
  def deliver_login_links(email, url_fun) when is_binary(email) and is_function(url_fun, 1) do
    email = String.trim(email)

    from(c in Client,
      as: :client,
      where: c.email == ^email and not is_nil(c.portal_invited_at) and is_nil(c.archived_at),
      where:
        not exists(
          from t in ClientToken,
            where:
              t.client_id == parent_as(:client).id and t.context == "invite" and
                t.inserted_at > ago(1, "minute")
        ),
      preload: :user
    )
    |> Repo.all()
    |> Enum.each(fn client ->
      url = url_fun.(create_invite_token(client))
      ClientNotifier.deliver_portal_link(client, client.user, url)
    end)
  end

  @doc "Starts a client session and returns its token."
  def create_session_token(%Client{} = client) do
    {token, row} = ClientToken.build_session_token(client)
    Repo.insert!(row)
    token
  end

  @doc "The client behind a session token, or `nil`."
  def get_client_by_session_token(token) when is_binary(token) do
    Repo.one(ClientToken.verify_session_token_query(token))
  end

  @doc "Ends a client session."
  def delete_session_token(token) when is_binary(token) do
    Repo.delete_all(from t in ClientToken, where: t.token == ^token and t.context == "session")
    :ok
  end
end
