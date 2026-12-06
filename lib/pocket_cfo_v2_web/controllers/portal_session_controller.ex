defmodule PocketCfoV2Web.PortalSessionController do
  @moduledoc """
  A client signs in to their portal from the invitation link, and signs out.
  """
  use PocketCfoV2Web, :controller

  alias PocketCfoV2.Portal
  alias PocketCfoV2Web.ClientAuth

  plug :put_view, PocketCfoV2Web.PortalHTML

  # GET /portal/log-in/:token: show whose portal opens; the POST signs in, so mail
  # scanners that prefetch links cannot use up the link.
  def new(conn, %{"token" => token}) do
    case Portal.get_client_by_invite_token(token) do
      nil -> invalid(conn)
      client -> render(conn, :confirm, page_title: "Your portal", token: token, client: client)
    end
  end

  # POST /portal/log-in/:token
  def create(conn, %{"token" => token}) do
    case Portal.use_invite_token(token) do
      {:ok, client} -> ClientAuth.log_in_client(conn, client)
      :error -> invalid(conn)
    end
  end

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
