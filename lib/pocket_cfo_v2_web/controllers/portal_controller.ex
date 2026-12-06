defmodule PocketCfoV2Web.PortalController do
  @moduledoc """
  The signed-in client's portal. For now a placeholder with their name; card 8 brings
  the real page.
  """
  use PocketCfoV2Web, :controller

  plug :put_view, PocketCfoV2Web.PortalHTML

  def show(conn, _params) do
    client = conn.assigns.current_client
    render(conn, :show, page_title: client.legal_name, client: client)
  end
end
