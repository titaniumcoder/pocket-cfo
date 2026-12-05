defmodule PocketCfoV2Web.ClientLive.Show do
  @moduledoc """
  Placeholder for one client's page (`/clients/:id`) until the client detail page card
  builds it. Another company's client, or an unknown id, is "not found".
  """
  use PocketCfoV2Web, :live_view

  alias PocketCfoV2.Clients
  alias PocketCfoV2.Clients.Client

  @impl true
  def render(assigns) do
    ~H"""
    <Layouts.app flash={@flash} current_scope={@current_scope}>
      <.header>
        <span id="client-name">{@client.legal_name}</span>
        <:subtitle>Client {@client.number}</:subtitle>
      </.header>
    </Layouts.app>
    """
  end

  @impl true
  def mount(%{"id" => id}, _session, socket) do
    client =
      Clients.get_client(socket.assigns.current_scope, id) ||
        raise Ecto.NoResultsError, queryable: Client

    {:ok, assign(socket, client: client, page_title: client.legal_name)}
  end
end
