defmodule PocketCfoV2Web.ClientLive.Index do
  @moduledoc """
  The company's clients (`/clients`): a table ordered by name, each row
  opening the client's page. A switch shows the active clients or, at
  `/clients?show=archived`, the archived ones. With no clients yet, an empty state
  offers New client.
  """
  use PocketCfoV2Web, :live_view

  alias PocketCfoV2.Clients
  alias PocketCfoV2.Clients.{Client, Countries}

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

        <nav id="clients-filter" class="flex gap-1 text-sm" aria-label="Which clients">
          <.link
            :for={{show, label} <- [{:active, "Active"}, {:archived, "Archived"}]}
            id={"clients-filter-#{show}"}
            patch={filter_path(show)}
            aria-current={if(@show == show, do: "page")}
            class={[
              "rounded-field px-3 py-1.5 font-medium transition",
              if(@show == show,
                do: "bg-well text-ink",
                else: "text-muted hover:bg-well hover:text-ink"
              )
            ]}
          >
            {label}
          </.link>
        </nav>

        <p
          :if={@clients_empty? and @show == :archived}
          id="clients-archived-empty"
          class="rounded-panel border border-dashed border-hairline px-6 py-12 text-center text-sm text-muted"
        >
          No archived clients.
        </p>

        <div
          :if={@clients_empty? and @show == :active}
          id="clients-empty"
          class="rounded-panel border border-dashed border-hairline px-6 py-12 text-center"
        >
          <.icon name="hero-user-group" class="size-8 text-muted/70" />
          <p class="mt-3 font-medium text-ink">No clients yet</p>
          <p class="mt-1 text-sm text-muted">
            Add the companies you invoice to see them here.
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
            <:col :let={{_id, client}} label="Portal">
              <div class="flex items-center gap-3 whitespace-nowrap">
                <span id={"client-portal-#{client.id}"} class="text-muted">
                  {if Client.portal_on?(client), do: "Invited", else: "Off"}
                </span>
                <.button
                  :if={!client.archived_at}
                  id={"invite-client-#{client.id}"}
                  variant="ghost"
                  class="px-2 py-1"
                  phx-click="invite"
                  phx-value-id={client.id}
                  phx-disable-with="Sending..."
                >
                  {if Client.portal_on?(client), do: "Invite again", else: "Invite"}
                </.button>
              </div>
            </:col>
          </.table>
        </div>
      </div>
    </Layouts.app>
    """
  end

  @impl true
  def mount(_params, _session, socket) do
    {:ok, assign(socket, page_title: "Clients")}
  end

  @impl true
  def handle_params(params, _url, socket) do
    show = if params["show"] == "archived", do: :archived, else: :active
    clients = Clients.list_clients(socket.assigns.current_scope, archived: show == :archived)

    {:noreply,
     socket
     |> assign(show: show, clients_empty?: clients == [])
     |> stream(:clients, clients, reset: true)}
  end

  @impl true
  def handle_event("invite", %{"id" => id}, socket) do
    scope = socket.assigns.current_scope

    with %Client{} = client <- Clients.get_client(scope, id),
         {:ok, client} <- Clients.invite_client(scope, client, &url(~p"/portal/log-in/#{&1}")) do
      {:noreply,
       socket
       |> stream_insert(:clients, client)
       |> put_flash(:info, "Invitation sent to #{client.email}.")}
    else
      nil ->
        {:noreply, put_flash(socket, :error, "This client no longer exists.")}

      {:error, :not_found} ->
        {:noreply, put_flash(socket, :error, "This client no longer exists.")}

      {:error, :archived} ->
        {:noreply, put_flash(socket, :error, "An archived client cannot be invited.")}

      {:error, :not_sent} ->
        # the portal is on even though the mail failed: show that
        socket =
          case Clients.get_client(scope, id) do
            nil -> socket
            client -> stream_insert(socket, :clients, client)
          end

        {:noreply, put_flash(socket, :error, "The invitation mail could not be sent. Try again.")}
    end
  end

  defp filter_path(:active), do: ~p"/clients"
  defp filter_path(:archived), do: ~p"/clients?show=archived"
end
