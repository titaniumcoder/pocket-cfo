defmodule PocketCfoV2Web.PageController do
  use PocketCfoV2Web, :controller

  def home(conn, _params) do
    render(conn, :home)
  end
end
