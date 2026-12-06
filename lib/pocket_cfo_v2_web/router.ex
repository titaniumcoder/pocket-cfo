defmodule PocketCfoV2Web.Router do
  use PocketCfoV2Web, :router

  import PocketCfoV2Web.UserAuth
  import PocketCfoV2Web.ClientAuth

  # The CSP header comes from PocketCfoV2Web.ContentSecurityPolicy (a nonce per
  # request), which Sobelow cannot see.
  # sobelow_skip ["Config.CSP"]
  pipeline :browser do
    plug :accepts, ["html"]
    plug :fetch_session
    plug :fetch_live_flash
    plug :put_root_layout, html: {PocketCfoV2Web.Layouts, :root}
    plug :protect_from_forgery
    plug :put_secure_browser_headers
    plug PocketCfoV2Web.ContentSecurityPolicy
    plug :fetch_current_scope_for_user
  end

  # A client's portal: their own session (ClientAuth), never an owner's scope.
  pipeline :portal do
    plug :put_noindex
    plug :fetch_current_client
  end

  pipeline :api do
    plug :accepts, ["json"]
  end

  # Public marketing page; shows "Dashboard" instead of the sign-in buttons
  # when a session exists (current_scope comes from the :browser pipeline).
  scope "/", PocketCfoV2Web do
    pipe_through :browser

    get "/", PageController, :home
  end

  # The app itself starts at /dashboard and requires a login.
  scope "/", PocketCfoV2Web do
    pipe_through [:browser, :require_authenticated_user]

    get "/dashboard", PageController, :dashboard
  end

  # The client portal. Not in the owner scopes: the client signs in with the link
  # from their invitation, not with an owner login, and an owner may be signed in
  # in the same browser at the same time.
  scope "/portal", PocketCfoV2Web do
    pipe_through [:browser, :portal]

    # asking for a new link needs no session: the client may have none yet
    get "/log-in", PortalSessionController, :ask
    post "/log-in", PortalSessionController, :send_link
    get "/log-in/:token", PortalSessionController, :new
    post "/log-in/:token", PortalSessionController, :create
    delete "/log-out", PortalSessionController, :delete
  end

  scope "/portal", PocketCfoV2Web do
    pipe_through [:browser, :portal, :require_client]

    get "/", PortalController, :show
  end

  # Other scopes may use custom stacks.
  # scope "/api", PocketCfoV2Web do
  #   pipe_through :api
  # end

  # LiveDashboard, in every environment, for admin users only
  # (users.admin, set by seeds for OWNER_EMAIL).
  import Phoenix.LiveDashboard.Router

  scope "/admin" do
    pipe_through [:browser, :require_authenticated_user, :require_admin_user]

    live_dashboard "/dashboard",
      metrics: PocketCfoV2Web.Telemetry,
      csp_nonce_assign_key: :csp_nonce,
      on_mount: [
        {PocketCfoV2Web.UserAuth, :require_authenticated},
        {PocketCfoV2Web.UserAuth, :require_admin}
      ]
  end

  # Swoosh mailbox preview in development
  if Application.compile_env(:pocket_cfo_v2, :dev_routes) do
    # Not :browser: the mailbox preview has inline scripts and styles without
    # a CSP nonce.
    scope "/dev" do
      pipe_through [:fetch_session, :protect_from_forgery]

      forward "/mailbox", Plug.Swoosh.MailboxPreview
    end
  end

  ## Authentication routes

  scope "/", PocketCfoV2Web do
    pipe_through [:browser, :require_authenticated_user]

    live_session :require_authenticated_user,
      on_mount: [{PocketCfoV2Web.UserAuth, :require_authenticated}] do
      live "/users/settings", UserLive.Settings, :edit
      live "/users/settings/confirm-email/:token", UserLive.Settings, :confirm_email

      # The company's own clients: owner pages, so they need a login.
      live "/clients", ClientLive.Index, :index
      live "/clients/new", ClientLive.Form, :new
      live "/clients/:id/edit", ClientLive.Form, :edit
      live "/clients/:id", ClientLive.Show, :show
    end
  end

  scope "/", PocketCfoV2Web do
    pipe_through [:browser]

    live_session :current_user,
      on_mount: [{PocketCfoV2Web.UserAuth, :mount_current_scope}] do
      # Registration is kept in code for later but switched off: accounts are
      # created by an allowed GitHub login or by priv/repo/seeds.exs.
      # live "/users/register", UserLive.Registration, :new
      live "/users/log-in", UserLive.Login, :new
      live "/users/log-in/:token", UserLive.Confirmation, :new
    end

    post "/users/log-in", UserSessionController, :create
    delete "/users/log-out", UserSessionController, :delete

    # Confirming a link of an external login to an existing account
    # (before /auth/:provider so "link" is not taken for a provider).
    get "/auth/link", IdentityLinkController, :show
    post "/auth/link", IdentityLinkController, :create
    post "/auth/link/cancel", IdentityLinkController, :cancel
    get "/auth/link/:token", IdentityLinkController, :edit
    post "/auth/link/:token", IdentityLinkController, :update
    post "/auth/link/:token/cancel", IdentityLinkController, :cancel_token

    get "/auth/:provider", OAuthController, :request
    get "/auth/:provider/callback", OAuthController, :callback
  end
end
