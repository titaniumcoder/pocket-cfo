defmodule PocketCfoV2.Clients do
  @moduledoc """
  The clients a company invoices. Every function takes the caller's `%Scope{}` first
  and filters by its user in the query: another company's client is "not found".
  """

  import Ecto.Query, warn: false

  alias PocketCfoV2.Accounts.{Scope, User}
  alias PocketCfoV2.Clients.{Client, ClientNotifier}
  alias PocketCfoV2.Portal
  alias PocketCfoV2.Repo

  @doc """
  The scope's clients, ordered by name (ignoring case): the active ones, or with
  `archived: true` the archived ones.
  """
  def list_clients(%Scope{user: %User{id: user_id}}, opts \\ []) do
    from(c in Client,
      where: c.user_id == ^user_id,
      order_by: [asc: fragment("lower(?)", c.legal_name), asc: c.inserted_at]
    )
    |> where_archived(Keyword.get(opts, :archived, false))
    |> Repo.all()
  end

  defp where_archived(query, true), do: where(query, [c], not is_nil(c.archived_at))
  defp where_archived(query, false), do: where(query, [c], is_nil(c.archived_at))

  @doc """
  The scope's client with this id, or `nil` (also for another company's client or an
  id that is not a UUID).
  """
  def get_client(%Scope{user: %User{id: user_id}}, id) do
    case Ecto.UUID.cast(id) do
      {:ok, id} -> Repo.get_by(Client, id: id, user_id: user_id)
      :error -> nil
    end
  end

  @doc """
  Creates a client for the scope's company.
  """
  def create_client(%Scope{user: %User{id: user_id}}, attrs) do
    %Client{user_id: user_id}
    |> Client.changeset(attrs)
    |> Repo.insert()
  end

  @doc """
  Updates one of the scope's clients.
  """
  def update_client(%Scope{user: %User{id: user_id}}, %Client{user_id: user_id} = client, attrs) do
    client
    |> Client.changeset(attrs)
    |> Repo.update()
  end

  def update_client(%Scope{}, %Client{}, _attrs), do: {:error, :not_found}

  @doc """
  Archives one of the scope's clients; it leaves the active list but keeps its data.
  """
  def archive_client(%Scope{} = scope, %Client{} = client),
    do: set_archived_at(scope, client, DateTime.utc_now(:second))

  @doc """
  Brings an archived client back to the active list.
  """
  def restore_client(%Scope{} = scope, %Client{} = client),
    do: set_archived_at(scope, client, nil)

  defp set_archived_at(%Scope{user: %User{id: user_id}}, %Client{id: id}, archived_at) do
    from(c in Client, where: c.id == ^id and c.user_id == ^user_id, select: c)
    |> Repo.update_all(set: [archived_at: archived_at, updated_at: DateTime.utc_now(:second)])
    |> case do
      {1, [client]} -> {:ok, client}
      {0, []} -> {:error, :not_found}
    end
  end

  @doc """
  Invites one of the scope's clients to their portal, which turns it on, and mails the
  sign-in link to the contact email; `url_fun` turns the token into that link. Inviting
  again sends a new link that replaces the earlier one. An archived client cannot be
  invited. `{:error, :not_sent}` when the mail could not be sent: the portal is on, and
  inviting again retries.
  """
  def invite_client(%Scope{}, %Client{archived_at: %DateTime{}}, _url_fun),
    do: {:error, :archived}

  def invite_client(%Scope{user: %User{id: user_id} = owner}, %Client{id: id}, url_fun)
      when is_function(url_fun, 1) do
    now = DateTime.utc_now(:second)

    from(c in Client,
      where: c.id == ^id and c.user_id == ^user_id and is_nil(c.archived_at),
      select: c
    )
    |> Repo.update_all(set: [portal_invited_at: now, updated_at: now])
    |> case do
      {1, [client]} ->
        url = url_fun.(Portal.create_invite_token(client))

        case ClientNotifier.deliver_portal_invitation(client, owner, url) do
          {:ok, _email} -> {:ok, client}
          {:error, _reason} -> {:error, :not_sent}
        end

      {0, []} ->
        {:error, :not_found}
    end
  end

  @doc """
  Deletes one of the scope's clients for good. Until invoices exist, any client can be
  deleted.
  """
  def delete_client(%Scope{user: %User{id: user_id}}, %Client{id: id}) do
    from(c in Client, where: c.id == ^id and c.user_id == ^user_id)
    |> Repo.delete_all()
    |> case do
      {1, _} -> :ok
      {0, _} -> {:error, :not_found}
    end
  end

  @doc """
  A changeset for the form. A new client is given the scope's company so the
  contact-email check looks at the right clients.
  """
  def change_client(%Scope{user: %User{id: user_id}}, %Client{} = client, attrs \\ %{}) do
    %{client | user_id: client.user_id || user_id}
    |> Client.changeset(attrs)
  end
end
