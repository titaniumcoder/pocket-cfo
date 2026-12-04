defmodule PocketCfoV2Web.Layouts do
  @moduledoc """
  This module holds layouts and related functionality
  used by your application.
  """
  use PocketCfoV2Web, :html

  # Embed all files in layouts/* within this module.
  # The default root.html.heex file contains the HTML
  # skeleton of your application, namely HTML headers
  # and other static content.
  embed_templates "layouts/*"

  @doc """
  Renders your app layout.

  This function is typically invoked from every template,
  and it often contains your application menu, sidebar,
  or similar.

  ## Examples

      <Layouts.app flash={@flash}>
        <h1>Content</h1>
      </Layouts.app>

  """
  attr :flash, :map, required: true, doc: "the map of flash messages"

  attr :current_scope, :map,
    default: nil,
    doc: "the current [scope](https://phoenix.hexdocs.pm/scopes.html)"

  slot :inner_block, required: true

  def app(assigns) do
    ~H"""
    <header class="border-b border-hairline bg-surface/80 backdrop-blur supports-[backdrop-filter]:bg-surface/70 sticky top-0 z-40">
      <div class="mx-auto flex h-14 max-w-[1240px] items-center gap-4 px-5">
        <.link navigate={~p"/"} class="flex items-center gap-2 font-bold tracking-tight text-ink">
          <span class="grid size-7 place-items-center rounded-lg bg-primary text-on-primary text-xs">
            CFO
          </span>
          <span>Pocket CFO</span>
          <span
            :if={dev_routes?()}
            id="env-badge"
            title="Development environment"
            class="rounded-full bg-warn-soft px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-[0.06em] text-warn"
          >
            Dev
          </span>
        </.link>

        <div class="flex-1" />

        <nav id="tools-nav" class="flex items-center gap-1">
          <.link
            :if={dev_routes?()}
            id="nav-mailbox"
            href="/dev/mailbox"
            class={tool_link_class()}
          >
            <.icon name="hero-inbox-micro" class="size-4" /> Mailbox
          </.link>
          <.link
            :if={dev_routes?() || PocketCfoV2Web.UserAuth.admin?(@current_scope)}
            id="nav-dashboard"
            href={~p"/admin/dashboard"}
            class={tool_link_class()}
          >
            <.icon name="hero-chart-bar-micro" class="size-4" /> Dashboard
          </.link>
        </nav>

        <.theme_toggle />

        <div :if={@current_scope} id="user-menu" class="flex items-center gap-1">
          <.link
            navigate={~p"/users/settings"}
            class="flex items-center gap-2 rounded-full py-1 pl-1 pr-3 text-sm text-muted transition hover:bg-well hover:text-ink"
          >
            <img
              :if={@current_scope.user.avatar_url}
              src={@current_scope.user.avatar_url}
              alt=""
              class="size-7 rounded-full"
            />
            <.icon :if={!@current_scope.user.avatar_url} name="hero-user-circle" class="size-7" />
            <span class="hidden sm:inline">{@current_scope.user.name || @current_scope.user.email}</span>
            <span
              :if={@current_scope.user.admin}
              id="admin-badge"
              title="Admin"
              class="-ml-1 inline-flex text-muted/70"
            >
              <.icon name="hero-shield-check-micro" class="size-3.5" />
              <span class="sr-only">Admin</span>
            </span>
          </.link>
          <.link
            id="log-out"
            href={~p"/users/log-out"}
            method="delete"
            class="rounded-field px-3 py-1.5 text-sm font-medium text-muted transition hover:bg-well hover:text-ink"
          >
            Log out
          </.link>
        </div>
      </div>
    </header>

    <main class="mx-auto max-w-[1240px] px-5 py-8">
      {render_slot(@inner_block)}
    </main>

    <.flash_group flash={@flash} />
    """
  end

  # Dev-only tools (mailbox) appear when the dev routes are compiled in.
  defp dev_routes?, do: Application.get_env(:pocket_cfo_v2, :dev_routes, false)

  defp tool_link_class do
    [
      "inline-flex items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-medium uppercase",
      "tracking-[0.06em] text-muted transition hover:bg-well hover:text-ink"
    ]
  end

  @doc """
  Shows the flash group with standard titles and content.

  ## Examples

      <.flash_group flash={@flash} />
  """
  attr :flash, :map, required: true, doc: "the map of flash messages"
  attr :id, :string, default: "flash-group", doc: "the optional id of flash container"

  def flash_group(assigns) do
    ~H"""
    <div id={@id} aria-live="polite">
      <.flash kind={:info} flash={@flash} />
      <.flash kind={:error} flash={@flash} />

      <.flash
        id="client-error"
        kind={:error}
        title={gettext("We can't find the internet")}
        phx-disconnected={
          show(".phx-client-error #client-error")
          |> JS.remove_attribute("hidden", to: ".phx-client-error #client-error")
        }
        phx-connected={hide("#client-error") |> JS.set_attribute({"hidden", ""})}
        hidden
      >
        {gettext("Attempting to reconnect")}
        <.icon name="hero-arrow-path" class="ml-1 size-3 motion-safe:animate-spin" />
      </.flash>

      <.flash
        id="server-error"
        kind={:error}
        title={gettext("Something went wrong!")}
        phx-disconnected={
          show(".phx-server-error #server-error")
          |> JS.remove_attribute("hidden", to: ".phx-server-error #server-error")
        }
        phx-connected={hide("#server-error") |> JS.set_attribute({"hidden", ""})}
        hidden
      >
        {gettext("Attempting to reconnect")}
        <.icon name="hero-arrow-path" class="ml-1 size-3 motion-safe:animate-spin" />
      </.flash>
    </div>
    """
  end

  @doc """
  Provides dark vs light theme toggle based on themes defined in app.css.

  See <head> in root.html.heex which applies the theme before page load.
  """
  def theme_toggle(assigns) do
    ~H"""
    <div class="relative flex items-center rounded-full border border-hairline bg-well p-0.5">
      <div class="absolute inset-y-0.5 left-0.5 w-7 rounded-full bg-surface shadow-sm transition-[left] duration-150 [[data-theme=light]_&]:left-[1.875rem] [[data-theme=dark]_&]:left-[3.625rem] [[data-theme-source=system]_&]:!left-0.5" />

      <button
        :for={
          {theme, icon} <- [
            system: "hero-computer-desktop-micro",
            light: "hero-sun-micro",
            dark: "hero-moon-micro"
          ]
        }
        type="button"
        class="relative grid size-7 cursor-pointer place-items-center text-muted hover:text-ink"
        phx-click={JS.dispatch("phx:set-theme")}
        data-phx-theme={theme}
        aria-label={"#{theme} theme"}
      >
        <.icon name={icon} class="size-4" />
      </button>
    </div>
    """
  end
end
