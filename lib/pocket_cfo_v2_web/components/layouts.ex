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
      <div class="mx-auto flex h-14 max-w-[1240px] items-center gap-2 whitespace-nowrap px-4 md:gap-4 md:px-5">
        <.link
          navigate={if(@current_scope, do: ~p"/dashboard", else: ~p"/")}
          class="flex items-center gap-2 font-bold tracking-tight text-ink"
        >
          <.logo_mark id="app-logo" class="size-7" />
          <span class="hidden md:inline">Pocket CFO</span>
          <span
            :if={dev_routes?()}
            id="env-badge"
            title="Development environment"
            class="rounded-full bg-warn-soft px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-[0.06em] text-warn"
          >
            Dev
          </span>
        </.link>

        <nav :if={@current_scope} id="app-nav" class="ml-2 flex items-center gap-0.5 md:ml-4 md:gap-1">
          <.link id="nav-clients" navigate={~p"/clients"} class={tool_link_class()} title="Clients">
            <.icon name="hero-users-micro" class="size-4" />
            <span class="hidden md:inline">Clients</span>
          </.link>
        </nav>

        <div class="flex-1" />

        <nav id="tools-nav" class="flex items-center gap-0.5 md:gap-1">
          <.link
            :if={dev_routes?()}
            id="nav-mailbox"
            href="/dev/mailbox"
            class={tool_link_class()}
            aria-label="Mailbox"
            title="Mailbox"
          >
            <.icon name="hero-inbox-micro" class="size-4" />
            <span class="hidden md:inline">Mailbox</span>
          </.link>
          <.link
            :if={dev_routes?() || PocketCfoV2Web.UserAuth.admin?(@current_scope)}
            id="nav-dashboard"
            href={~p"/admin/dashboard"}
            class={tool_link_class()}
            aria-label="Dashboard"
            title="Dashboard"
          >
            <.icon name="hero-chart-bar-micro" class="size-4" />
            <span class="hidden md:inline">Dashboard</span>
          </.link>
        </nav>

        <.theme_toggle />

        <div :if={@current_scope} id="user-menu" class="flex items-center gap-1">
          <.link
            navigate={~p"/users/settings"}
            aria-label="Settings"
            class="flex items-center gap-2 rounded-full p-1 text-sm md:pr-3 text-muted transition hover:bg-well hover:text-ink"
          >
            <img
              :if={@current_scope.user.avatar_url}
              src={@current_scope.user.avatar_url}
              alt=""
              class="size-7 rounded-full"
            />
            <.icon :if={!@current_scope.user.avatar_url} name="hero-user-circle" class="size-7" />
            <span class="hidden md:inline">{@current_scope.user.name || @current_scope.user.email}</span>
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
            aria-label="Log out"
            title="Log out"
            class="inline-flex items-center rounded-field p-2 text-sm font-medium text-muted transition hover:bg-well hover:text-ink md:px-3 md:py-1.5"
          >
            <.icon name="hero-arrow-right-start-on-rectangle" class="size-5 md:hidden" />
            <span class="hidden md:inline">Log out</span>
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

  @doc """
  Layout of the public pages (the marketing page at `/`).

  Top right: "Dashboard" with a session, otherwise "Sign in" and a
  "Register" button that stays disabled while registration is switched off.
  """
  attr :flash, :map, required: true
  attr :current_scope, :map, default: nil
  slot :inner_block, required: true

  def marketing(assigns) do
    ~H"""
    <header class="sticky top-0 z-40 border-b border-hairline/70 bg-canvas/75 backdrop-blur">
      <div class="mx-auto flex h-16 max-w-[1240px] items-center gap-2 whitespace-nowrap px-4 sm:gap-4 sm:px-5">
        <.link href={~p"/"} class="flex items-center gap-2 font-bold tracking-tight text-ink">
          <.logo_mark id="marketing-logo" class="size-7" />
          <span class="hidden sm:inline">Pocket CFO</span>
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

        <.theme_toggle />

        <nav id="marketing-nav" class="flex items-center gap-2">
          <%= if @current_scope do %>
            <.button id="marketing-dashboard" href={~p"/dashboard"} variant="primary">
              Dashboard <.icon name="hero-arrow-right-micro" class="size-4" />
            </.button>
          <% else %>
            <.button id="marketing-sign-in" href={~p"/users/log-in"} variant="ghost">
              Sign in
            </.button>
            <%!-- On phones the hero shows Register already. --%>
            <span class="hidden sm:block"><.register_soon id="marketing-register" /></span>
          <% end %>
        </nav>
      </div>
    </header>

    <main>
      {render_slot(@inner_block)}
    </main>

    <footer class="border-t border-hairline">
      <div class="mx-auto flex max-w-[1240px] flex-wrap items-center justify-between gap-3 px-5 py-8 text-xs text-muted">
        <span>© {Date.utc_today().year} Pocket CFO</span>
        <span>Made for one-person companies.</span>
      </div>
    </footer>

    <.flash_group flash={@flash} />
    """
  end

  @doc """
  The register button while registration is switched off: visible, greyed
  out, not clickable.
  """
  attr :id, :string, required: true
  attr :class, :any, default: nil

  def register_soon(assigns) do
    ~H"""
    <span
      id={@id}
      role="button"
      aria-disabled="true"
      title="Registration opens soon"
      class={[
        "inline-flex cursor-not-allowed select-none items-center gap-2 rounded-field border border-hairline",
        "px-4 py-2.5 text-sm font-semibold text-muted opacity-60",
        @class
      ]}
    >
      Register
      <span class="rounded-full bg-well px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-[0.06em]">
        Soon
      </span>
    </span>
    """
  end

  @doc """
  The Pocket CFO mark: a stitched wallet with what's in the bank (grey) beside
  what's set aside (red) and what's yours today (green). One set of colours
  for light and dark mode; `priv/static/images/logo.svg` is the same drawing.
  """
  attr :id, :string, default: nil
  attr :class, :any, default: nil

  def logo_mark(assigns) do
    ~H"""
    <svg id={@id} class={@class} viewBox="0 14 200 172" aria-hidden="true">
      <rect x="14" y="40" width="172" height="124" rx="20" fill="#2a6fdb" />
      <rect
        x="26"
        y="52"
        width="148"
        height="100"
        rx="12"
        stroke="#ffffff"
        stroke-width="5"
        stroke-dasharray="9 7"
        stroke-linecap="round"
        fill="none"
        opacity=".75"
      />
      <path d="M128 82 H186 V122 H128 a20 20 0 0 1 0 -40 Z" fill="#174ea6" />
      <circle cx="140" cy="102" r="9" fill="#ffffff" />
      <rect x="40" y="70" width="26" height="74" rx="5" fill="#3f4652" />
      <path d="M76 75 a5 5 0 0 1 5 -5 h16 a5 5 0 0 1 5 5 V96 H76 Z" fill="#e8908a" />
      <path d="M76 99 H102 V139 a5 5 0 0 1 -5 5 h-16 a5 5 0 0 1 -5 -5 Z" fill="#5cc97f" />
    </svg>
    """
  end

  # Dev-only tools (mailbox) appear when the dev routes are compiled in.
  defp dev_routes?, do: Application.get_env(:pocket_cfo_v2, :dev_routes, false)

  defp tool_link_class do
    [
      "inline-flex items-center gap-1.5 rounded-full p-2 text-xs font-medium uppercase md:px-3 md:py-1.5",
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
    <%!-- A column of toasts below the header, so they never cover its menu. --%>
    <div
      id={@id}
      aria-live="polite"
      class="pointer-events-none fixed inset-x-4 top-[4.5rem] z-50 flex flex-col items-center gap-2 sm:left-auto sm:right-4 sm:items-end"
    >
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
