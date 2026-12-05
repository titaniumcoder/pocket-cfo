defmodule PocketCfoV2Web.ClientLive.IndexTest do
  use PocketCfoV2Web.ConnCase, async: true

  import Phoenix.LiveViewTest

  test "signed out sends you to sign in", %{conn: conn} do
    assert {:error, {:redirect, %{to: "/users/log-in"}}} = live(conn, ~p"/clients")
  end

  describe "signed in" do
    setup :register_and_log_in_user

    test "New client opens the form", %{conn: conn} do
      {:ok, lv, _html} = live(conn, ~p"/clients")

      {:ok, form, _html} =
        lv |> element("#new-client") |> render_click() |> follow_redirect(conn, ~p"/clients/new")

      assert has_element?(form, "#client-form")
    end

    test "the top navigation links to the clients", %{conn: conn} do
      {:ok, lv, _html} = live(conn, ~p"/clients/new")
      assert has_element?(lv, ~s|#nav-clients[href="/clients"]|)
    end
  end
end
