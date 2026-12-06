defmodule PocketCfoV2Web.PortalSessionController do
  @moduledoc """
  A client signs in to their portal from the invitation link, asks for a new link, and
  signs out.
  """
  use PocketCfoV2Web, :controller

  alias PocketCfoV2.Portal
  alias PocketCfoV2Web.ClientAuth

  plug :put_view, PocketCfoV2Web.PortalHTML

  # GET /portal/log-in/:token: show whose portal opens; the POST signs in, so mail
  # scanners that prefetch links do not start sessions.
  def new(conn, %{"token" => token}) do
    case Portal.get_client_by_invite_token(token) do
      nil -> invalid(conn)
      client -> render(conn, :confirm, page_title: "Your portal", token: token, client: client)
    end
  end

  # POST /portal/log-in/:token
  def create(conn, %{"token" => token}) do
    case Portal.get_client_by_invite_token(token) do
      nil -> invalid(conn)
      client -> ClientAuth.log_in_client(conn, client)
    end
  end

  # GET /portal/log-in: ask for a new link with the contact email.
  def ask(conn, _params) do
    render(conn, :ask,
      page_title: "Sign in to your portal",
      form: Phoenix.Component.to_form(%{}, as: :portal)
    )
  end

  # POST /portal/log-in: the same answer whether or not the address has a portal.
  def send_link(conn, %{"portal" => %{"email" => email}}) when is_binary(email) do
    :ok = Portal.deliver_login_links(email, &url(~p"/portal/log-in/#{&1}"))
    render(conn, :sent, page_title: "Check your mail", email: String.trim(email))
  end

  def send_link(conn, _params), do: redirect(conn, to: ~p"/portal/log-in")

  # DELETE /portal/log-out
  def delete(conn, _params) do
    conn
    |> put_flash(:info, "Signed out of your portal.")
    |> ClientAuth.log_out_client()
  end

  defp invalid(conn) do
    conn
    |> put_status(:not_found)
    |> render(:invalid, page_title: "Link not valid")
  end
end
