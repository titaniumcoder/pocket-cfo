defmodule PocketCfoV2Web.PageControllerTest do
  use PocketCfoV2Web.ConnCase, async: true

  test "GET / requires login", %{conn: conn} do
    conn = get(conn, ~p"/")
    assert redirected_to(conn) == ~p"/users/log-in"
  end

  describe "logged in" do
    setup :register_and_log_in_user

    test "GET / shows the home page", %{conn: conn} do
      conn = get(conn, ~p"/")
      assert html_response(conn, 200) =~ ~s(id="home")
    end
  end

  test "registration is switched off", %{conn: conn} do
    conn = get(conn, "/users/register")
    assert conn.status == 404
  end
end
