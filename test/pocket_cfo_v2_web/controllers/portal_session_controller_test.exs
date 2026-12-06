defmodule PocketCfoV2Web.PortalSessionControllerTest do
  use PocketCfoV2Web.ConnCase, async: true

  import Ecto.Query
  import PocketCfoV2.AccountsFixtures
  import PocketCfoV2.ClientsFixtures

  alias PocketCfoV2.Accounts.Scope
  alias PocketCfoV2.Clients
  alias PocketCfoV2.Portal
  alias PocketCfoV2.Portal.ClientToken
  alias PocketCfoV2.Repo

  setup do
    scope = Scope.for_user(user_fixture())

    {:ok, client} =
      Clients.invite_client(scope, client_fixture(scope, %{legal_name: "Globex Ltd"}), & &1)

    %{scope: scope, client: client, token: Portal.create_invite_token(client)}
  end

  describe "signing in from the invitation link" do
    test "the link in the invitation mail signs the client in", %{conn: conn, scope: scope} do
      client = client_fixture(scope)
      {:ok, _} = Clients.invite_client(scope, client, &url(~p"/portal/log-in/#{&1}"))
      to = [{"", client.email}]
      assert_received {:email, %{to: ^to} = email}
      [_, path] = Regex.run(~r{http://[^/]+(/portal/log-in/[\w-]+)}, email.text_body)

      assert html_response(get(conn, path), 200) =~ client.legal_name
      conn = post(build_conn(), path)
      assert redirected_to(conn) == ~p"/portal"
      assert get_session(conn, :client_token)
    end

    test "the link shows whose portal opens and uses nothing up", %{
      conn: conn,
      client: client,
      token: token
    } do
      conn = get(conn, ~p"/portal/log-in/#{token}")

      html = html_response(conn, 200)
      assert html =~ ~s(id="portal-log-in")
      assert html =~ "Globex Ltd"
      assert get_resp_header(conn, "x-robots-tag") == ["noindex"]
      assert Portal.get_client_by_invite_token(token).id == client.id
    end

    test "signing in opens the portal", %{conn: conn, token: token} do
      conn = post(conn, ~p"/portal/log-in/#{token}")
      assert redirected_to(conn) == ~p"/portal"
      assert get_session(conn, :client_token)

      conn = get(recycle(conn), ~p"/portal")
      assert html_response(conn, 200) =~ ~s(id="portal")
      assert html_response(conn, 200) =~ "Globex Ltd"
      assert get_resp_header(conn, "x-robots-tag") == ["noindex"]
    end

    test "the link signs in again, also after signing out, for 14 days", %{
      conn: conn,
      client: client,
      token: token
    } do
      conn = post(conn, ~p"/portal/log-in/#{token}")
      conn = delete(recycle(conn), ~p"/portal/log-out")
      refute get_session(conn, :client_token)

      conn = post(recycle(conn), ~p"/portal/log-in/#{token}")
      assert redirected_to(conn) == ~p"/portal"
      assert get_session(conn, :client_token)

      from(t in ClientToken, where: t.client_id == ^client.id and t.context == "invite")
      |> Repo.update_all(set: [inserted_at: DateTime.add(DateTime.utc_now(:second), -15, :day)])

      conn = post(build_conn(), ~p"/portal/log-in/#{token}")
      assert html_response(conn, 404) =~ ~s(id="portal-link-invalid")
      refute get_session(conn, :client_token)
    end

    test "an unknown or broken link signs nobody in", %{conn: conn} do
      assert html_response(get(conn, ~p"/portal/log-in/nope"), 404) =~ "portal-link-invalid"

      conn = post(build_conn(), ~p"/portal/log-in/#{Base.url_encode64("x", padding: false)}")
      assert html_response(conn, 404) =~ "portal-link-invalid"
      refute get_session(conn, :client_token)
    end

    test "an archived client's link does not work", %{
      conn: conn,
      scope: scope,
      client: client,
      token: token
    } do
      {:ok, _} = Clients.archive_client(scope, client)
      assert html_response(post(conn, ~p"/portal/log-in/#{token}"), 404) =~ "portal-link-invalid"
    end
  end

  describe "asking for a new link" do
    test "the page asks for the email", %{conn: conn} do
      conn = get(conn, ~p"/portal/log-in")
      assert html_response(conn, 200) =~ ~s(id="portal-ask-link")
      assert get_resp_header(conn, "x-robots-tag") == ["noindex"]
    end

    test "an invited client's email gets a link that signs in", %{conn: conn, client: client} do
      age_invite(client)

      conn = post(conn, ~p"/portal/log-in", portal: %{email: client.email})

      assert html_response(conn, 200) =~ ~s(id="portal-link-sent")
      to = [{"", client.email}]
      assert_received {:email, %{to: ^to, subject: "Your link to " <> _} = mail}
      [_, path] = Regex.run(~r{http://[^/]+(/portal/log-in/[\w-]+)}, mail.text_body)
      assert redirected_to(post(build_conn(), path)) == ~p"/portal"
    end

    test "any other address gets the same answer and no mail", %{conn: conn, client: client} do
      age_invite(client)

      known =
        conn |> post(~p"/portal/log-in", portal: %{email: client.email}) |> html_response(200)

      unknown =
        build_conn()
        |> post(~p"/portal/log-in", portal: %{email: "nobody@example.com"})
        |> html_response(200)

      assert unknown =~ ~s(id="portal-link-sent")

      "#{client.email}</span>"

      assert_received {:email, %{subject: "Your link to " <> _}}
      to = [{"", "nobody@example.com"}]
      refute_received {:email, %{to: ^to}}
      assert known =~ "has a portal"
      assert unknown =~ "has a portal"
    end

    test "a form without an email goes back to the page", %{conn: conn} do
      assert redirected_to(post(conn, ~p"/portal/log-in", %{})) == ~p"/portal/log-in"
    end

    test "the page for a dead link offers a new one", %{conn: conn} do
      html = conn |> get(~p"/portal/log-in/nope") |> html_response(404)
      assert html =~ ~s(id="ask-new-link")
      assert html =~ ~s(href="/portal/log-in")
    end
  end

  # the invitation in setup made a token just now; move it past the one-minute throttle
  defp age_invite(client) do
    from(t in ClientToken, where: t.client_id == ^client.id and t.context == "invite")
    |> Repo.update_all(set: [inserted_at: DateTime.add(DateTime.utc_now(:second), -2, :minute)])
  end

  describe "the portal" do
    test "without a client session it sends you away", %{conn: conn} do
      conn = get(conn, ~p"/portal")
      assert redirected_to(conn) == ~p"/portal/log-in"
      assert Phoenix.Flash.get(conn.assigns.flash, :error) =~ "Sign in"
    end

    test "an owner's login is not a client session", %{conn: conn} do
      conn = conn |> log_in_user(user_fixture()) |> get(~p"/portal")
      assert redirected_to(conn) == ~p"/portal/log-in"
    end

    test "a client session is not an owner's login", %{conn: conn, token: token} do
      conn = post(conn, ~p"/portal/log-in/#{token}")
      conn = get(recycle(conn), ~p"/clients")
      assert redirected_to(conn) == ~p"/users/log-in"
    end

    test "the portal shows only the signed-in client", %{conn: conn, scope: scope, token: token} do
      other = client_fixture(scope, %{legal_name: "Initech AG"})

      conn = post(conn, ~p"/portal/log-in/#{token}")
      html = conn |> recycle() |> get(~p"/portal") |> html_response(200)

      assert html =~ "Globex Ltd"
      refute html =~ other.legal_name
    end

    test "archiving the client ends the session", %{
      conn: conn,
      scope: scope,
      client: client,
      token: token
    } do
      conn = post(conn, ~p"/portal/log-in/#{token}")
      {:ok, _} = Clients.archive_client(scope, client)

      assert redirected_to(get(recycle(conn), ~p"/portal")) == ~p"/portal/log-in"
    end
  end

  describe "signing out" do
    test "ends the client session and leaves an owner's login", %{conn: conn, token: token} do
      user = user_fixture()
      conn = conn |> log_in_user(user) |> post(~p"/portal/log-in/#{token}")
      client_token = get_session(conn, :client_token)
      assert get_session(conn, :user_token)

      conn = delete(recycle(conn), ~p"/portal/log-out")

      assert redirected_to(conn) == ~p"/portal/log-in"
      refute get_session(conn, :client_token)
      assert get_session(conn, :user_token)
      assert Portal.get_client_by_session_token(client_token) == nil
    end
  end
end
