defmodule PocketCfoV2Web.IdentityLinkController do
  @moduledoc """
  Confirms linking an external login (GitHub) to an existing account.

  When an OAuth login's verified email belongs to an existing account,
  `OAuthController` stores the pending identity in the session and sends the
  browser here. Nothing is linked until a link mailed to the account's
  address is opened and confirmed.
  """
  use PocketCfoV2Web, :controller

  alias PocketCfoV2.Accounts
  alias PocketCfoV2Web.UserAuth

  @pending_key :pending_identity

  plug :put_page_title

  defp put_page_title(conn, _opts), do: assign(conn, :page_title, "Link account")

  # GET /auth/link: offer to send the confirmation mail.
  def show(conn, _params) do
    case pending(conn) do
      {user, identity} -> render(conn, :pending, email: user.email, identity: identity)
      nil -> expired(conn)
    end
  end

  # POST /auth/link: mail the confirmation link to the existing account.
  def create(conn, _params) do
    case pending(conn) do
      {user, identity} ->
        Accounts.deliver_link_identity_instructions(user, identity, &url(~p"/auth/link/#{&1}"))

        conn
        |> delete_session(@pending_key)
        |> render(:sent, email: user.email, identity: identity)

      nil ->
        expired(conn)
    end
  end

  # GET /auth/link/:token: show what will be linked; a POST does it, so mail
  # scanners that prefetch links cannot confirm on their own.
  def edit(conn, %{"token" => token}) do
    case Accounts.get_link_identity_token(token) do
      {user, identity} ->
        render(conn, :confirm, token: token, email: user.email, identity: identity)

      nil ->
        invalid(conn)
    end
  end

  # POST /auth/link/:token: link and sign in.
  def update(conn, %{"token" => token}) do
    case Accounts.link_identity_by_token(token) do
      {:ok, user} ->
        conn
        |> put_flash(:info, "GitHub is now linked to your account.")
        |> UserAuth.log_in_user(user)

      {:error, :already_linked} ->
        conn
        |> put_flash(:error, "That login is already linked to another account.")
        |> redirect(to: ~p"/users/log-in")

      {:error, _} ->
        invalid(conn)
    end
  end

  # POST /auth/link/cancel: decline before any mail was sent.
  def cancel(conn, _params) do
    case pending(conn) do
      {user, identity} ->
        conn
        |> delete_session(@pending_key)
        |> render(:cancelled, email: user.email, identity: identity, support: support_email())

      nil ->
        redirect(conn, to: ~p"/users/log-in")
    end
  end

  # POST /auth/link/:token/cancel: decline from the mailed link; the token is
  # used up so the link cannot be confirmed later.
  def cancel_token(conn, %{"token" => token}) do
    case Accounts.decline_link_identity_token(token) do
      {user, identity} ->
        render(conn, :cancelled, email: user.email, identity: identity, support: support_email())

      nil ->
        invalid(conn)
    end
  end

  defp support_email do
    case Application.get_env(:pocket_cfo_v2, :support_email) do
      email when is_binary(email) and email != "" -> email
      _ -> nil
    end
  end

  defp pending(conn) do
    with %{"user_id" => user_id} = p <- get_session(conn, @pending_key),
         %Accounts.User{} = user <- Accounts.get_user(user_id) do
      {user, %{provider: p["provider"], provider_uid: p["provider_uid"], login: p["login"]}}
    else
      _ -> nil
    end
  end

  defp expired(conn) do
    conn
    |> put_flash(:error, "Please sign in again.")
    |> redirect(to: ~p"/users/log-in")
  end

  defp invalid(conn) do
    conn
    |> put_flash(:error, "The link is invalid or it has expired.")
    |> redirect(to: ~p"/users/log-in")
  end
end
