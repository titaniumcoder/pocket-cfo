defmodule PocketCfoV2Web.ClientLive.ShowTest do
  use PocketCfoV2Web.ConnCase, async: true

  import Phoenix.LiveViewTest
  import PocketCfoV2.AccountsFixtures
  import PocketCfoV2.ClientsFixtures

  alias PocketCfoV2.Accounts.Scope

  test "signed out sends you to sign in", %{conn: conn} do
    assert {:error, {:redirect, %{to: "/users/log-in"}}} =
             live(conn, ~p"/clients/#{Ecto.UUID.generate()}")
  end

  describe "signed in" do
    setup :register_and_log_in_user

    test "shows the company's own client", %{conn: conn, scope: scope} do
      client = client_fixture(scope, %{legal_name: "Globex Ltd"})
      {:ok, lv, _html} = live(conn, ~p"/clients/#{client}")
      assert has_element?(lv, "#client-name", "Globex Ltd")
    end

    test "another company's client is not found", %{conn: conn} do
      client = client_fixture(Scope.for_user(user_fixture()))
      assert_raise Ecto.NoResultsError, fn -> live(conn, ~p"/clients/#{client}") end
    end

    test "an unknown id is not found", %{conn: conn} do
      assert_raise Ecto.NoResultsError, fn ->
        live(conn, ~p"/clients/#{Ecto.UUID.generate()}")
      end

      assert_raise Ecto.NoResultsError, fn -> live(conn, ~p"/clients/abc") end
    end
  end
end
