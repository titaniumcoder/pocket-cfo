defmodule PocketCfoV2Web.PageController do
  use PocketCfoV2Web, :controller

  alias PocketCfoV2.Accounts

  def home(conn, _params) do
    identities = Accounts.list_user_identities(conn.assigns.current_scope.user)
    render(conn, :home, identities: identities)
  end
end
