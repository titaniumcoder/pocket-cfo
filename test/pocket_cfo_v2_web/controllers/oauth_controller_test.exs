defmodule PocketCfoV2Web.OAuthControllerTest do
  use PocketCfoV2Web.ConnCase, async: true

  alias PocketCfoV2.Accounts.Scope

  import PocketCfoV2.AccountsFixtures

  alias PocketCfoV2.Accounts

  # GitHub's token, user and emails endpoints, answered in-process.
  # `allowed_logins` is ["octocat"] in config/test.exs.
  defp stub_github(login, email, opts \\ []) do
    verified = Keyword.get(opts, :verified, true)
    extra_emails = Keyword.get(opts, :extra_emails, [])

    Req.Test.stub(PocketCfoV2Web.OAuthStub, fn conn ->
      case conn.request_path do
        "/login/oauth/access_token" ->
          Req.Test.json(conn, %{"access_token" => "gho_test", "token_type" => "bearer"})

        "/user" ->
          Req.Test.json(conn, %{
            "id" => 583_231,
            "login" => login,
            "name" => "The Octocat",
            "avatar_url" => "https://avatars.example.com/u/583231",
            "email" => nil
          })

        "/user/emails" ->
          Req.Test.json(
            conn,
            [%{"email" => email, "primary" => true, "verified" => verified} | extra_emails]
          )
      end
    end)
  end

  # Starts the flow and returns the conn (with the OAuth state in its session)
  # plus the state GitHub would echo back.
  defp start_flow(conn) do
    conn = get(conn, ~p"/auth/github")
    location = redirected_to(conn, 302)
    assert location =~ "https://github.com/login/oauth/authorize"
    %{"state" => state} = location |> URI.parse() |> Map.fetch!(:query) |> URI.decode_query()
    {conn, state}
  end

  describe "GET /auth/github" do
    test "redirects to GitHub with the user:email scope", %{conn: conn} do
      conn = get(conn, ~p"/auth/github")
      location = redirected_to(conn, 302)
      assert location =~ "scope=read%3Auser%2Cuser%3Aemail"
      assert location =~ "client_id=test-client-id"
    end

    test "rejects an unknown provider", %{conn: conn} do
      conn = get(conn, ~p"/auth/nope")
      assert redirected_to(conn) == ~p"/users/log-in"
      assert Phoenix.Flash.get(conn.assigns.flash, :error) =~ "Sign-in failed"
    end
  end

  describe "GET /auth/github/callback" do
    test "logs in an allowed login and creates the user", %{conn: conn} do
      stub_github("octocat", "octo@example.com")
      {conn, state} = start_flow(conn)

      conn = get(conn, ~p"/auth/github/callback?code=abc&state=#{state}")

      assert redirected_to(conn) == ~p"/dashboard"
      assert get_session(conn, :user_token)

      user = Accounts.get_user_by_email("octo@example.com")
      assert user.name == "The Octocat"

      assert [%{provider: "github", login: "octocat"}] =
               Accounts.list_user_identities(Scope.for_user(user))
    end

    test "allows logins case-insensitively", %{conn: conn} do
      stub_github("OctoCat", "octo2@example.com")
      {conn, state} = start_flow(conn)

      conn = get(conn, ~p"/auth/github/callback?code=abc&state=#{state}")
      assert redirected_to(conn) == ~p"/dashboard"
    end

    test "refuses a login that is not on the list", %{conn: conn} do
      stub_github("mallory", "mallory@example.com")
      {conn, state} = start_flow(conn)

      conn = get(conn, ~p"/auth/github/callback?code=abc&state=#{state}")

      assert redirected_to(conn) == ~p"/users/log-in"
      assert Phoenix.Flash.get(conn.assigns.flash, :error) =~ "not allowed"
      refute get_session(conn, :user_token)
      refute Accounts.get_user_by_email("mallory@example.com")
    end

    test "offers a link instead of linking when the email has an account", %{conn: conn} do
      existing = user_fixture()
      stub_github("octocat", existing.email)
      {conn, state} = start_flow(conn)

      conn = get(conn, ~p"/auth/github/callback?code=abc&state=#{state}")

      assert redirected_to(conn) == ~p"/auth/link"
      refute get_session(conn, :user_token)

      assert %{"user_id" => id, "provider" => "github", "login" => "octocat"} =
               get_session(conn, :pending_identity)

      assert id == existing.id
      assert Accounts.list_user_identities(Scope.for_user(existing)) == []
    end

    test "offers a link for a secondary verified email too", %{conn: conn} do
      existing = user_fixture()

      stub_github("octocat", "primary@example.com",
        extra_emails: [%{"email" => existing.email, "primary" => false, "verified" => true}]
      )

      {conn, state} = start_flow(conn)
      conn = get(conn, ~p"/auth/github/callback?code=abc&state=#{state}")

      assert redirected_to(conn) == ~p"/auth/link"
      refute Accounts.get_user_by_email("primary@example.com")
    end

    test "ignores unverified secondary emails and creates a new account", %{conn: conn} do
      existing = user_fixture()

      stub_github("octocat", "primary2@example.com",
        extra_emails: [%{"email" => existing.email, "primary" => false, "verified" => false}]
      )

      {conn, state} = start_flow(conn)
      conn = get(conn, ~p"/auth/github/callback?code=abc&state=#{state}")

      assert redirected_to(conn) == ~p"/dashboard"
      assert Accounts.list_user_identities(Scope.for_user(existing)) == []
      assert Accounts.get_user_by_email("primary2@example.com")
    end

    test "refuses a new account without a verified email", %{conn: conn} do
      stub_github("octocat", "unverified@example.com", verified: false)
      {conn, state} = start_flow(conn)

      conn = get(conn, ~p"/auth/github/callback?code=abc&state=#{state}")

      assert redirected_to(conn) == ~p"/users/log-in"
      assert Phoenix.Flash.get(conn.assigns.flash, :error) =~ "verified"
    end

    test "fails on a state mismatch", %{conn: conn} do
      stub_github("octocat", "octo@example.com")
      {conn, _state} = start_flow(conn)

      conn = get(conn, ~p"/auth/github/callback?code=abc&state=forged")

      assert redirected_to(conn) == ~p"/users/log-in"
      refute get_session(conn, :user_token)
    end

    test "fails without a started flow", %{conn: conn} do
      conn = get(conn, ~p"/auth/github/callback?code=abc&state=whatever")
      assert redirected_to(conn) == ~p"/users/log-in"
    end
  end
end
