defmodule PocketCfoV2Web.ClientAuth do
  @moduledoc """
  The client's session for their portal, kept apart from an owner's login: its own
  session key (`:client_token`), so an owner and a client can be signed in side by side
  in one browser, and signing one out leaves the other.
  """
  use PocketCfoV2Web, :verified_routes

  import Plug.Conn
  import Phoenix.Controller

  alias PocketCfoV2.Portal

  @session_key :client_token

  @doc "Signs the client in and goes to their portal."
  def log_in_client(conn, client) do
    if token = get_session(conn, @session_key), do: Portal.delete_session_token(token)

    conn
    |> configure_session(renew: true)
    |> put_session(@session_key, Portal.create_session_token(client))
    |> redirect(to: ~p"/portal")
  end

  @doc "Signs the client out; an owner's login in the same browser stays."
  def log_out_client(conn) do
    if token = get_session(conn, @session_key), do: Portal.delete_session_token(token)

    conn
    |> delete_session(@session_key)
    |> configure_session(renew: true)
    |> redirect(to: ~p"/portal/log-in")
  end

  @doc "Assigns `:current_client`: the signed-in client, or `nil`."
  def fetch_current_client(conn, _opts) do
    client =
      if token = get_session(conn, @session_key), do: Portal.get_client_by_session_token(token)

    assign(conn, :current_client, client)
  end

  @doc "Lets only a signed-in client through."
  def require_client(conn, _opts) do
    if conn.assigns.current_client do
      conn
    else
      conn
      |> put_flash(:error, "Sign in to see your portal.")
      |> redirect(to: ~p"/portal/log-in")
      |> halt()
    end
  end

  @doc "Keeps portal pages out of search engines."
  def put_noindex(conn, _opts), do: put_resp_header(conn, "x-robots-tag", "noindex")
end
