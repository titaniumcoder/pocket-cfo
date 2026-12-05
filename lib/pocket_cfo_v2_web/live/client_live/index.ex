defmodule PocketCfoV2Web.ClientLive.Index do
  @moduledoc """
  Placeholder for the company's client list (`/clients`) until the client list card
  builds it: a heading and the New client button, so links and navigation have a target.
  """
  use PocketCfoV2Web, :live_view

  @impl true
  def render(assigns) do
    ~H"""
    <Layouts.app flash={@flash} current_scope={@current_scope}>
      <div class="mx-auto max-w-2xl space-y-7">
        <.header>
          Clients
          <:actions>
            <.button id="new-client" variant="primary" navigate={~p"/clients/new"}>
              <.icon name="hero-plus" class="size-4" /> New client
            </.button>
          </:actions>
        </.header>
      </div>
    </Layouts.app>
    """
  end

  @impl true
  def mount(_params, _session, socket) do
    {:ok, assign(socket, page_title: "Clients")}
  end
end
