defmodule PocketCfoV2Web.UserLive.SettingsTest do
  use PocketCfoV2Web.ConnCase, async: true

  alias PocketCfoV2.Accounts.Scope

  alias PocketCfoV2.Accounts
  import Phoenix.LiveViewTest
  import PocketCfoV2.AccountsFixtures

  describe "Settings page" do
    test "renders settings page", %{conn: conn} do
      {:ok, lv, _html} =
        conn
        |> log_in_user(user_fixture())
        |> live(~p"/users/settings")

      assert has_element?(lv, "#email_form")
      refute has_element?(lv, "#password_form")
      assert page_title(lv) == "Settings · Pocket CFO"
    end

    test "redirects if user is not logged in", %{conn: conn} do
      assert {:error, redirect} = live(conn, ~p"/users/settings")

      assert {:redirect, %{to: path, flash: flash}} = redirect
      assert path == ~p"/users/log-in"
      assert %{"error" => "You must log in to access this page."} = flash
    end

    test "redirects if user is not in sudo mode", %{conn: conn} do
      {:ok, conn} =
        conn
        |> log_in_user(user_fixture(),
          token_authenticated_at: DateTime.add(DateTime.utc_now(:second), -11, :minute)
        )
        |> live(~p"/users/settings")
        |> follow_redirect(conn, ~p"/users/log-in")

      assert conn.resp_body =~ "You must re-authenticate to access this page."
    end
  end

  describe "update email form" do
    setup %{conn: conn} do
      user = user_fixture()
      %{conn: log_in_user(conn, user), user: user}
    end

    test "updates the user email", %{conn: conn, user: user} do
      new_email = unique_user_email()

      {:ok, lv, _html} = live(conn, ~p"/users/settings")

      result =
        lv
        |> form("#email_form", %{
          "user" => %{"email" => new_email}
        })
        |> render_submit()

      assert result =~ "A link to confirm your email"
      assert Accounts.get_user_by_email(user.email)
    end

    test "renders errors with invalid data (phx-change)", %{conn: conn} do
      {:ok, lv, _html} = live(conn, ~p"/users/settings")

      result =
        lv
        |> element("#email_form")
        |> render_change(%{
          "action" => "update_email",
          "user" => %{"email" => "with spaces"}
        })

      assert result =~ ~s(id="email_form")
      assert result =~ "must have the @ sign and no spaces"
    end

    test "renders errors with invalid data (phx-submit)", %{conn: conn, user: user} do
      {:ok, lv, _html} = live(conn, ~p"/users/settings")

      result =
        lv
        |> form("#email_form", %{
          "user" => %{"email" => user.email}
        })
        |> render_submit()

      assert result =~ ~s(id="email_form")
      assert result =~ "did not change"
    end
  end

  describe "confirm email" do
    setup %{conn: conn} do
      user = user_fixture()
      email = unique_user_email()

      token =
        extract_user_token(fn url ->
          Accounts.deliver_user_update_email_instructions(%{user | email: email}, user.email, url)
        end)

      %{conn: log_in_user(conn, user), token: token, email: email, user: user}
    end

    test "updates the user email once", %{conn: conn, user: user, token: token, email: email} do
      {:error, redirect} = live(conn, ~p"/users/settings/confirm-email/#{token}")

      assert {:live_redirect, %{to: path, flash: flash}} = redirect
      assert path == ~p"/users/settings"
      assert %{"info" => message} = flash
      assert message == "Email changed successfully."
      refute Accounts.get_user_by_email(user.email)
      assert Accounts.get_user_by_email(email)

      # use confirm token again
      {:error, redirect} = live(conn, ~p"/users/settings/confirm-email/#{token}")
      assert {:live_redirect, %{to: path, flash: flash}} = redirect
      assert path == ~p"/users/settings"
      assert %{"error" => message} = flash
      assert message == "Email change link is invalid or it has expired."
    end

    test "does not update email with invalid token", %{conn: conn, user: user} do
      {:error, redirect} = live(conn, ~p"/users/settings/confirm-email/oops")
      assert {:live_redirect, %{to: path, flash: flash}} = redirect
      assert path == ~p"/users/settings"
      assert %{"error" => message} = flash
      assert message == "Email change link is invalid or it has expired."
      assert Accounts.get_user_by_email(user.email)
    end

    test "redirects if user is not logged in", %{token: token} do
      conn = build_conn()
      {:error, redirect} = live(conn, ~p"/users/settings/confirm-email/#{token}")
      assert {:redirect, %{to: path, flash: flash}} = redirect
      assert path == ~p"/users/log-in"
      assert %{"error" => message} = flash
      assert message == "You must log in to access this page."
    end
  end

  describe "connected logins" do
    setup %{conn: conn} do
      user = user_fixture()

      token =
        extract_user_token(fn url ->
          Accounts.deliver_link_identity_instructions(
            user,
            %{provider: "github", provider_uid: "583231", login: "octocat"},
            url
          )
        end)

      {:ok, _} = Accounts.link_identity_by_token(token)
      [identity] = Accounts.list_user_identities(Scope.for_user(user))
      %{conn: log_in_user(conn, user), user: user, identity: identity}
    end

    test "lists and disconnects GitHub", %{conn: conn, user: user, identity: identity} do
      {:ok, lv, _html} = live(conn, ~p"/users/settings")
      assert has_element?(lv, "#identity-#{identity.id}")

      lv |> element("#disconnect-identity-#{identity.id}") |> render_click()

      refute has_element?(lv, "#identity-#{identity.id}")
      assert has_element?(lv, "#no-identities")
      assert Accounts.list_user_identities(Scope.for_user(user)) == []
    end

    test "cannot disconnect another user's login", %{user: user, identity: identity} do
      other = user_fixture()

      assert {:error, :not_found} =
               Accounts.delete_user_identity(Scope.for_user(other), identity.id)

      assert [_] = Accounts.list_user_identities(Scope.for_user(user))
    end

    test "an unknown or malformed id is not found", %{user: user} do
      scope = Scope.for_user(user)

      assert {:error, :not_found} = Accounts.delete_user_identity(scope, Ecto.UUID.generate())
      assert {:error, :not_found} = Accounts.delete_user_identity(scope, "1")
      assert {:error, :not_found} = Accounts.delete_user_identity(scope, "not-a-uuid")
      assert [_] = Accounts.list_user_identities(scope)
    end
  end
end
