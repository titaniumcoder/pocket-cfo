defmodule PocketCfoV2Web.OAuthController do
  @moduledoc """
  Login through an external OAuth provider (GitHub today).

  Providers are configured under `config :pocket_cfo_v2, :oauth_providers`,
  keyed by name:

      github: [
        strategy: PocketCfoV2Web.OAuth.Github,
        client_id: "...",
        client_secret: "...",
        # `:any`, or the list of provider logins allowed to sign in
        allowed_logins: ["titaniumcoder"]
      ]

  Any other key is passed to the Assent strategy as config. Adding a provider
  means adding an entry there and a button on the login page.
  """
  use PocketCfoV2Web, :controller

  require Logger

  alias PocketCfoV2.Accounts
  alias PocketCfoV2Web.UserAuth

  @session_key :oauth_session_params

  def request(conn, %{"provider" => provider}) do
    with {:ok, strategy, config, _allowed} <- provider_config(provider),
         {:ok, %{url: url, session_params: session_params}} <- strategy.authorize_url(config) do
      conn
      |> put_session(@session_key, session_params)
      |> redirect(external: url)
    else
      error -> fail(conn, provider, error)
    end
  end

  def callback(conn, %{"provider" => provider} = params) do
    session_params = get_session(conn, @session_key)
    conn = delete_session(conn, @session_key)

    with {:ok, strategy, config, allowed} <- provider_config(provider),
         {:ok, session_params} <- require_session_params(session_params),
         config = Keyword.put(config, :session_params, session_params),
         {:ok, %{user: info}} <- strategy.callback(config, params),
         :ok <- check_allowed(allowed, info["preferred_username"]) do
      attrs = identity_attrs(info)

      case Accounts.resolve_identity_login(provider, attrs) do
        {:ok, user} ->
          conn
          |> put_flash(:info, "Welcome, #{user.name || attrs.login}!")
          |> UserAuth.log_in_user(user)

        {:link_required, user} ->
          # An account already uses one of this login's verified emails.
          # Nothing is linked here: IdentityLinkController offers to confirm
          # the link through a mail to that account.
          conn
          |> put_session(:pending_identity, %{
            "user_id" => user.id,
            "provider" => provider,
            "provider_uid" => to_string(attrs.provider_uid),
            "login" => attrs.login
          })
          |> redirect(to: ~p"/auth/link")

        {:error, :no_verified_email} ->
          conn
          |> put_flash(:error, "Your account has no verified primary email address.")
          |> redirect(to: ~p"/users/log-in")

        error ->
          fail(conn, provider, error)
      end
    else
      {:error, :not_allowed} ->
        conn
        |> put_flash(:error, "This account is not allowed to sign in.")
        |> redirect(to: ~p"/users/log-in")

      error ->
        fail(conn, provider, error)
    end
  end

  defp provider_config(provider) do
    providers = Application.get_env(:pocket_cfo_v2, :oauth_providers, [])

    case Enum.find(providers, fn {name, _} -> Atom.to_string(name) == provider end) do
      {_name, opts} ->
        {strategy, opts} = Keyword.pop!(opts, :strategy)
        {allowed, opts} = Keyword.pop(opts, :allowed_logins, [])

        if opts[:client_id] in [nil, ""] do
          {:error, :not_configured}
        else
          redirect_uri = url(~p"/auth/#{provider}/callback")
          {:ok, strategy, Keyword.put(opts, :redirect_uri, redirect_uri), allowed}
        end

      nil ->
        {:error, :unknown_provider}
    end
  end

  defp require_session_params(nil), do: {:error, :missing_session_params}
  defp require_session_params(params), do: {:ok, params}

  defp check_allowed(:any, _login), do: :ok

  defp check_allowed(allowed, login) when is_list(allowed) and is_binary(login) do
    login = String.downcase(login)
    if Enum.any?(allowed, &(String.downcase(&1) == login)), do: :ok, else: {:error, :not_allowed}
  end

  defp check_allowed(_allowed, _login), do: {:error, :not_allowed}

  defp identity_attrs(info) do
    %{
      provider_uid: info["sub"],
      login: info["preferred_username"],
      email: info["email"],
      email_verified: info["email_verified"] == true,
      verified_emails: info["verified_emails"] || [],
      name: info["name"],
      avatar_url: info["picture"]
    }
  end

  defp fail(conn, provider, error) do
    Logger.warning("OAuth login via #{inspect(provider)} failed: #{inspect(error)}")

    conn
    |> put_flash(:error, "Sign-in failed. Please try again.")
    |> redirect(to: ~p"/users/log-in")
  end
end
