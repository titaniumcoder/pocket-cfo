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

  describe "the portal" do
    test "without a client session it sends you away", %{conn: conn} do
      conn = get(conn, ~p"/portal")
      assert redirected_to(conn) == ~p"/"
      assert Phoenix.Flash.get(conn.assigns.flash, :error) =~ "invitation"
    end

    test "an owner's login is not a client session", %{conn: conn} do
      conn = conn |> log_in_user(user_fixture()) |> get(~p"/portal")
      assert redirected_to(conn) == ~p"/"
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

      assert redirected_to(get(recycle(conn), ~p"/portal")) == ~p"/"
    end
  end

  describe "signing out" do
    test "ends the client session and leaves an owner's login", %{conn: conn, token: token} do
      user = user_fixture()
      conn = conn |> log_in_user(user) |> post(~p"/portal/log-in/#{token}")
      client_token = get_session(conn, :client_token)
      assert get_session(conn, :user_token)

      conn = delete(recycle(conn), ~p"/portal/log-out")

      assert redirected_to(conn) == ~p"/"
      refute get_session(conn, :client_token)
      assert get_session(conn, :user_token)
      assert Portal.get_client_by_session_token(client_token) == nil
    end
  end
end
