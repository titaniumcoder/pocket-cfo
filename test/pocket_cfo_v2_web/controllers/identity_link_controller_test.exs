defmodule PocketCfoV2Web.IdentityLinkControllerTest do
  use PocketCfoV2Web.ConnCase, async: true

  alias PocketCfoV2.Accounts.Scope

  import PocketCfoV2.AccountsFixtures

  alias PocketCfoV2.Accounts

  setup %{conn: conn} do
    user = user_fixture()

    pending = %{
      "user_id" => user.id,
      "provider" => "github",
      "provider_uid" => "583231",
      "login" => "octocat"
    }

    %{user: user, conn: init_test_session(conn, pending_identity: pending)}
  end

  test "GET /auth/link offers to email the link", %{conn: conn, user: user} do
    conn = get(conn, ~p"/auth/link")
    html = html_response(conn, 200)
    assert html =~ ~s(id="identity-link-send")
    assert html =~ user.email
  end

  test "GET /auth/link without a pending login goes back to log in" do
    conn = get(build_conn(), ~p"/auth/link")
    assert redirected_to(conn) == ~p"/users/log-in"
  end

  test "the full flow: mail, confirm page, link and sign in", %{conn: conn, user: user} do
    conn = post(conn, ~p"/auth/link")
    assert html_response(conn, 200) =~ ~s(id="identity-link-sent")
    refute get_session(conn, :pending_identity)
    assert Accounts.list_user_identities(Scope.for_user(user)) == []

    assert_received {:email, %{subject: "Link your GitHub login"} = email}
    assert email.to == [{"", user.email}]
    [_, token] = Regex.run(~r{/auth/link/([\w-]+)}, email.text_body)

    conn = get(build_conn(), ~p"/auth/link/#{token}")
    assert html_response(conn, 200) =~ ~s(id="identity-link-confirm")
    # showing the confirm page links nothing
    assert Accounts.list_user_identities(Scope.for_user(user)) == []

    conn = post(build_conn(), ~p"/auth/link/#{token}")
    assert redirected_to(conn) == ~p"/dashboard"
    assert get_session(conn, :user_token)

    assert [%{provider: "github", provider_uid: "583231", login: "octocat"}] =
             Accounts.list_user_identities(Scope.for_user(user))
  end

  test "an invalid token links nothing" do
    conn = post(build_conn(), ~p"/auth/link/not-a-token")
    assert redirected_to(conn) == ~p"/users/log-in"
    assert Phoenix.Flash.get(conn.assigns.flash, :error) =~ "invalid"
  end

  describe "declining" do
    test "Cancel on the offer clears the pending login and explains", %{conn: conn, user: user} do
      conn = post(conn, ~p"/auth/link/cancel")
      html = html_response(conn, 200)

      assert html =~ ~s(id="identity-link-cancelled")
      assert html =~ ~s(href="mailto:support@example.com")
      assert html =~ user.email
      refute get_session(conn, :pending_identity)
      refute get_session(conn, :user_token)
      assert Accounts.list_user_identities(Scope.for_user(user)) == []

      # nothing left to send a mail for
      conn = post(recycle(conn), ~p"/auth/link")
      assert redirected_to(conn) == ~p"/users/log-in"
    end

    test "Cancel from the mailed link uses up the token", %{conn: conn, user: user} do
      post(conn, ~p"/auth/link")
      assert_received {:email, %{subject: "Link your GitHub login"} = email}
      [_, token] = Regex.run(~r{/auth/link/([\w-]+)}, email.text_body)

      conn = get(build_conn(), ~p"/auth/link/#{token}")
      assert html_response(conn, 200) =~ ~s(id="identity-link-decline")

      conn = post(build_conn(), ~p"/auth/link/#{token}/cancel")
      assert html_response(conn, 200) =~ ~s(id="identity-link-cancelled")

      conn = post(build_conn(), ~p"/auth/link/#{token}")
      assert redirected_to(conn) == ~p"/users/log-in"
      assert Accounts.list_user_identities(Scope.for_user(user)) == []
    end
  end
end
