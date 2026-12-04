defmodule PocketCfoV2Web.Router do
  use PocketCfoV2Web, :router

  import PocketCfoV2Web.UserAuth

  pipeline :browser do
    plug :accepts, ["html"]
    plug :fetch_session
    plug :fetch_live_flash
    plug :put_root_layout, html: {PocketCfoV2Web.Layouts, :root}
    plug :protect_from_forgery
    plug :put_secure_browser_headers
    plug :fetch_current_scope_for_user
  end

  pipeline :api do
    plug :accepts, ["json"]
  end

  scope "/", PocketCfoV2Web do
    pipe_through [:browser, :require_authenticated_user]

    get "/", PageController, :home
  end

  # Other scopes may use custom stacks.
  # scope "/api", PocketCfoV2Web do
  #   pipe_through :api
  # end

  # Enable LiveDashboard and Swoosh mailbox preview in development
  if Application.compile_env(:pocket_cfo_v2, :dev_routes) do
    # If you want to use the LiveDashboard in production, you should put
    # it behind authentication and allow only admins to access it.
    # If your application does not have an admins-only section yet,
    # you can use Plug.BasicAuth to set up some basic authentication
    # as long as you are also using SSL (which you should anyway).
    import Phoenix.LiveDashboard.Router

    scope "/dev" do
      pipe_through :browser

      live_dashboard "/dashboard", metrics: PocketCfoV2Web.Telemetry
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
