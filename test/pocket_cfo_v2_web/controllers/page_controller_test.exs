defmodule PocketCfoV2Web.PageControllerTest do
  use PocketCfoV2Web.ConnCase, async: true

  import PocketCfoV2.AccountsFixtures

  alias PocketCfoV2.Accounts

  defp has?(html, selector) do
    html |> LazyHTML.from_document() |> LazyHTML.query(selector) |> Enum.any?()
  end

  defp title(html) do
    html
    |> LazyHTML.from_document()
    |> LazyHTML.query("title")
    |> LazyHTML.text()
    |> String.trim()
  end

  describe "GET / (marketing page)" do
    test "is public and offers sign in, with register greyed out", %{conn: conn} do
      html = conn |> get(~p"/") |> html_response(200)

      assert has?(html, "#hero")
      assert has?(html, "#yours-today-preview")
      assert has?(html, "#still-to-come-preview")
      assert has?(html, "svg#marketing-logo")
      assert has?(html, ~s(link[rel="icon"][href="/images/favicon.svg"]))
      assert has?(html, ~s(#marketing-sign-in[href="/users/log-in"]))
      assert has?(html, ~s(#marketing-register[aria-disabled="true"]))
      refute has?(html, "#marketing-register[href]")
      refute has?(html, "#marketing-dashboard")
      assert title(html) == "Pocket CFO"
    end

    test "offers the dashboard instead when logged in", %{conn: conn} do
      html = conn |> log_in_user(user_fixture()) |> get(~p"/") |> html_response(200)

      assert has?(html, ~s(#marketing-dashboard[href="/dashboard"]))
      refute has?(html, "#marketing-sign-in")
      refute has?(html, "#marketing-register")
    end
  end

  describe "Content-Security-Policy" do
    test "is sent with a per-request nonce that the inline theme script carries", %{conn: conn} do
      conn = get(conn, ~p"/")
      [csp] = get_resp_header(conn, "content-security-policy")
      [_, nonce] = Regex.run(~r/script-src 'self' 'nonce-([^']+)'/, csp)

      assert csp =~ "default-src 'self'"
      assert csp =~ "object-src 'none'"
      refute csp =~ "unsafe-eval"
      assert has?(html_response(conn, 200), ~s(script[nonce="#{nonce}"]))

      [other] = build_conn() |> get(~p"/") |> get_resp_header("content-security-policy")
      refute other =~ nonce
    end
  end

  describe "GET /dashboard" do
    test "requires login", %{conn: conn} do
      conn = get(conn, ~p"/dashboard")
      assert redirected_to(conn) == ~p"/users/log-in"
    end

    test "shows the dashboard", %{conn: conn} do
      html = conn |> log_in_user(user_fixture()) |> get(~p"/dashboard") |> html_response(200)
      assert has?(html, "#dashboard")
      assert title(html) == "Pocket CFO"
    end

    test "shows only the logged-in user's data", %{conn: conn} do
      me = user_fixture()
      other = user_fixture()

      {:ok, _} =
        %Accounts.UserIdentity{user_id: other.id}
        |> Accounts.UserIdentity.changeset(%{
          provider: "github",
          provider_uid: "999",
          login: "someone-else"
        })
        |> PocketCfoV2.Repo.insert()

      html = conn |> log_in_user(me) |> get(~p"/dashboard") |> html_response(200)

      assert html =~ me.email
      refute html =~ other.email
      refute html =~ "someone-else"
    end
  end

  test "registration is switched off", %{conn: conn} do
    conn = get(conn, "/users/register")
    assert conn.status == 404
  end
end
