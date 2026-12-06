defmodule PocketCfoV2Web.AdminDashboardTest do
  use PocketCfoV2Web.ConnCase, async: true

  import PocketCfoV2.AccountsFixtures

  alias PocketCfoV2.Accounts
  alias PocketCfoV2.Accounts.User

  test "requires login", %{conn: conn} do
    conn = get(conn, ~p"/admin/dashboard")
    assert redirected_to(conn) == ~p"/users/log-in"
  end

  test "refuses users without the admin flag", %{conn: conn} do
    conn = conn |> log_in_user(user_fixture()) |> get(~p"/admin/dashboard")
    assert redirected_to(conn) == ~p"/dashboard"
    assert Phoenix.Flash.get(conn.assigns.flash, :error) =~ "not allowed"
  end

  test "shows the dashboard to admins, and the header links to it", %{conn: conn} do
    {:ok, admin} = Accounts.set_admin(user_fixture(), true)
    conn = log_in_user(conn, admin)

    assert conn |> get(~p"/admin/dashboard") |> redirected_to() =~ "/admin/dashboard/home"
    assert conn |> get(~p"/admin/dashboard/home") |> html_response(200)

    html = conn |> get(~p"/dashboard") |> html_response(200)
    assert html =~ ~s(id="nav-dashboard")
    assert html =~ ~s(id="admin-badge")
  end

  test "admins see the Ecto stats of the repo", %{conn: conn} do
    {:ok, admin} = Accounts.set_admin(user_fixture(), true)

    html =
      conn
      |> log_in_user(admin)
      |> get(~p"/admin/dashboard/ecto_stats")
      |> html_response(200)

    refute html =~ "should be installed"
    assert html =~ "PocketCfoV2.Repo"
  end

  test "the header hides the dashboard link from non-admins", %{conn: conn} do
    html = conn |> log_in_user(user_fixture()) |> get(~p"/dashboard") |> html_response(200)
    refute html =~ ~s(id="nav-dashboard")
    # dev routes are off in test, so no mailbox link either
    refute html =~ ~s(id="nav-mailbox")
    refute html =~ ~s(id="env-badge")
    refute html =~ ~s(id="admin-badge")
  end

  test "the admin flag cannot be set through a changeset" do
    changeset =
      User.email_changeset(%User{}, %{
        "admin" => true,
        "email" => "x@example.com"
      })

    refute Ecto.Changeset.get_change(changeset, :admin)
  end
end
