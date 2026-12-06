defmodule PocketCfoV2.Clients do
  @moduledoc """
  The clients a company invoices. Every function takes the caller's `%Scope{}` first
  and filters by its user in the query: another company's client is "not found".
  """

  import Ecto.Query, warn: false

  alias PocketCfoV2.Accounts.{Scope, User}
  alias PocketCfoV2.Clients.Client
  alias PocketCfoV2.Repo

  @doc """
  The scope's clients, ordered by name (ignoring case), then number.
  """
  def list_clients(%Scope{user: %User{id: user_id}}) do
    from(c in Client,
      where: c.user_id == ^user_id,
      order_by: [asc: fragment("lower(?)", c.legal_name), asc: c.number]
    )
    |> Repo.all()
  end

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
  Creates a client and gives it the company's next number (highest + 1, from 1).
  """
  def create_client(%Scope{user: %User{id: user_id}}, attrs) do
    Repo.transact(fn ->
      %Client{user_id: user_id, number: next_number(user_id)}
      |> Client.changeset(attrs)
      |> Repo.insert()
    end)
  end

  @doc """
  Updates one of the scope's clients. The number never changes.
  """
  def update_client(%Scope{user: %User{id: user_id}}, %Client{user_id: user_id} = client, attrs) do
    client
    |> Client.changeset(attrs)
    |> Repo.update()
  end

  def update_client(%Scope{}, %Client{}, _attrs), do: {:error, :not_found}

  @doc """
  A changeset for the form. A new client is given the scope's company so the
  contact-email check looks at the right clients.
  """
  def change_client(%Scope{user: %User{id: user_id}}, %Client{} = client, attrs \\ %{}) do
    %{client | user_id: client.user_id || user_id}
    |> Client.changeset(attrs)
  end

  defp next_number(user_id) do
    from(c in Client, where: c.user_id == ^user_id, select: max(c.number))
    |> Repo.one()
    |> Kernel.||(0)
    |> Kernel.+(1)
  end
end
