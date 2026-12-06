defmodule PocketCfoV2.Portal do
  @moduledoc """
  A client's way into their portal: the invitation link and the client-only session.

  Unlike `PocketCfoV2.Clients`, these functions start from a token, not from an
  owner's `%Scope{}`: the person using them is the client. A token only ever reaches
  its own client.
  """

  import Ecto.Query, warn: false

  alias PocketCfoV2.Clients.Client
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
