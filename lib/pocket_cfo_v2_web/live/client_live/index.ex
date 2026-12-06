defmodule PocketCfoV2Web.ClientLive.Index do
  @moduledoc """
  The company's clients (`/clients`): a table ordered by name, each row
  opening the client's page. With no clients yet, an empty state offers New client.
  """
  use PocketCfoV2Web, :live_view

  alias PocketCfoV2.Clients
  alias PocketCfoV2.Clients.Countries

  @impl true
  def render(assigns) do
    ~H"""
    <Layouts.app flash={@flash} current_scope={@current_scope}>
      <div class="mx-auto max-w-3xl space-y-7">
        <.header>
          Clients
          <:actions>
            <.button id="new-client" variant="primary" navigate={~p"/clients/new"}>
              <.icon name="hero-plus" class="size-4" /> New client
            </.button>
          </:actions>
        </.header>

        <div
          :if={@clients_empty?}
          id="clients-empty"
          class="rounded-panel border border-dashed border-hairline px-6 py-12 text-center"
        >
          <.icon name="hero-user-group" class="size-8 text-muted/70" />
          <p class="mt-3 font-medium text-ink">No clients yet</p>
          <p class="mt-1 text-sm text-muted">
            Add the companies you invoice; each gets the next client number.
          </p>
          <.button id="new-client-empty" class="mt-5" navigate={~p"/clients/new"}>
            <.icon name="hero-plus" class="size-4" /> New client
          </.button>
        </div>

        <div
          :if={!@clients_empty?}
          class="overflow-x-auto rounded-panel border border-hairline bg-surface"
        >
          <.table
            id="clients"
            rows={@streams.clients}
            row_click={fn {_id, client} -> JS.navigate(~p"/clients/#{client}") end}
          >
            <:col :let={{_id, client}} label="No.">
              <span class="text-muted">{client.number}</span>
            </:col>
            <:col :let={{_id, client}} label="Name">
              <.link
                id={"client-link-#{client.id}"}
                navigate={~p"/clients/#{client}"}
                class="font-medium text-ink hover:underline"
              >
                {client.legal_name}
              </.link>
            </:col>
            <:col :let={{_id, client}} label="City">
              <span id={"client-country-#{client.id}"} title={Countries.name(client.country_code)}>
                <span aria-hidden="true">{Countries.flag(client.country_code)}</span>
                <span class="sr-only">{Countries.name(client.country_code)}</span>
              </span>
              {client.city}
            </:col>
            <:col :let={{_id, client}} label="Contact email">
              <span class="block max-w-56 truncate">{client.email}</span>
            </:col>
          </.table>
        </div>
      </div>
    </Layouts.app>
    """
  end

  @impl true
  def mount(_params, _session, socket) do
    clients = Clients.list_clients(socket.assigns.current_scope)

    {:ok,
     socket
     |> assign(page_title: "Clients", clients_empty?: clients == [])
     |> stream(:clients, clients)}
  end
end
