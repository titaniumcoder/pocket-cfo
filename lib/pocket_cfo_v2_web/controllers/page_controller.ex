defmodule PocketCfoV2Web.PageController do
  use PocketCfoV2Web, :controller

  alias PocketCfoV2.Accounts

  @doc "Public marketing page."
  def home(conn, _params) do
    render(conn, :home)
  end

  @doc "Start of the app, behind the login."
  def dashboard(conn, _params) do
    identities = Accounts.list_user_identities(conn.assigns.current_scope)
    render(conn, :dashboard, identities: identities)
  end
end
