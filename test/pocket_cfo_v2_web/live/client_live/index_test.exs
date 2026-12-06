defmodule PocketCfoV2Web.ClientLive.IndexTest do
  use PocketCfoV2Web.ConnCase, async: true

  import Phoenix.LiveViewTest
  import PocketCfoV2.AccountsFixtures
  import PocketCfoV2.ClientsFixtures

  alias PocketCfoV2.Accounts.Scope
  alias PocketCfoV2.Clients
  alias PocketCfoV2.Clients.Client

  test "signed out sends you to sign in", %{conn: conn} do
    assert {:error, {:redirect, %{to: "/users/log-in"}}} = live(conn, ~p"/clients")
  end

  describe "signed in" do
    setup :register_and_log_in_user

    test "lists the company's clients by name", %{conn: conn, scope: scope} do
      second = client_fixture(scope, %{legal_name: "Zeta AG", city: "Bern", country_code: "CH"})
      first = client_fixture(scope, %{legal_name: "Alpha GmbH", city: "Wien", country_code: "AT"})

      {:ok, lv, _html} = live(conn, ~p"/clients")

      refute has_element?(lv, "#clients-empty")
      assert has_element?(lv, "#clients-#{second.id}", "Zeta AG")
      assert has_element?(lv, "#clients-#{second.id}", "Bern")
      assert has_element?(lv, "#clients-#{second.id}", second.email)
      assert has_element?(lv, ~s|#client-country-#{second.id}[title="Switzerland"]|, "🇨🇭")
      assert has_element?(lv, "#clients-#{first.id}", "Alpha GmbH")
      assert has_element?(lv, ~s|#client-country-#{first.id}[title="Austria"]|, "🇦🇹")

      ids =
        lv
        |> render()
        |> LazyHTML.from_fragment()
        |> LazyHTML.query("#clients > tr")
        |> LazyHTML.attribute("id")

      assert ids == ["clients-#{first.id}", "clients-#{second.id}"]
    end

    test "the name opens the client's page", %{conn: conn, scope: scope} do
      client = client_fixture(scope)
      {:ok, lv, _html} = live(conn, ~p"/clients")

      {:ok, show, _html} =
        lv
        |> element("#client-link-#{client.id}")
        |> render_click()
        |> follow_redirect(conn, ~p"/clients/#{client}")

      assert has_element?(show, "#client-name", client.legal_name)
    end

    test "another company's clients are not listed", %{conn: conn, scope: scope} do
      own = client_fixture(scope)
      foreign = client_fixture(Scope.for_user(user_fixture()))

      {:ok, lv, _html} = live(conn, ~p"/clients")

      assert has_element?(lv, "#clients-#{own.id}")
      refute has_element?(lv, "#clients-#{foreign.id}")
    end

    test "with no clients, the empty state offers New client", %{conn: conn} do
      {:ok, lv, _html} = live(conn, ~p"/clients")

      assert has_element?(lv, "#clients-empty")
      refute has_element?(lv, "#clients")

      {:ok, form, _html} =
        lv
        |> element("#new-client-empty")
        |> render_click()
        |> follow_redirect(conn, ~p"/clients/new")

      assert has_element?(form, "#client-form")
    end

    test "archived clients sit behind the Archived switch", %{conn: conn, scope: scope} do
      active = client_fixture(scope, %{legal_name: "Active AG"})
      {:ok, archived} = Clients.archive_client(scope, client_fixture(scope))

      {:ok, lv, _html} = live(conn, ~p"/clients")
      assert has_element?(lv, ~s|#clients-filter-active[aria-current="page"]|)
      assert has_element?(lv, "#clients-#{active.id}")
      refute has_element?(lv, "#clients-#{archived.id}")

      lv |> element("#clients-filter-archived") |> render_click()
      assert_patch(lv, ~p"/clients?show=archived")
      assert has_element?(lv, ~s|#clients-filter-archived[aria-current="page"]|)
      assert has_element?(lv, "#clients-#{archived.id}")
      refute has_element?(lv, "#clients-#{active.id}")

      lv |> element("#clients-filter-active") |> render_click()
      assert_patch(lv, ~p"/clients")
      assert has_element?(lv, "#clients-#{active.id}")
    end

    test "with no archived clients, the Archived view says so", %{conn: conn, scope: scope} do
      client_fixture(scope)
      {:ok, lv, _html} = live(conn, ~p"/clients?show=archived")

      assert has_element?(lv, "#clients-archived-empty")
      refute has_element?(lv, "#clients-empty")
    end

    test "another company's archived clients are not listed", %{conn: conn} do
      other = Scope.for_user(user_fixture())
      {:ok, foreign} = Clients.archive_client(other, client_fixture(other))

      {:ok, lv, _html} = live(conn, ~p"/clients?show=archived")
      refute has_element?(lv, "#clients-#{foreign.id}")
      assert has_element?(lv, "#clients-archived-empty")
    end

    test "a row shows the portal state and invites", %{conn: conn, scope: scope} do
      client = client_fixture(scope)
      {:ok, lv, _html} = live(conn, ~p"/clients")
      assert has_element?(lv, "#client-portal-#{client.id}", "Off")

      lv |> element("#invite-client-#{client.id}", "Invite") |> render_click()

      assert has_element?(lv, "#flash-info", "Invitation sent to #{client.email}.")
      assert has_element?(lv, "#client-portal-#{client.id}", "Invited")
      assert has_element?(lv, "#invite-client-#{client.id}", "Invite again")
      assert Client.portal_on?(Clients.get_client(scope, client.id))
      to = [{"", client.email}]
      assert_received {:email, %{to: ^to}}
    end

    test "inviting another company's client by id does nothing", %{conn: conn} do
      other = Scope.for_user(user_fixture())
      foreign = client_fixture(other)
      {:ok, lv, _html} = live(conn, ~p"/clients")

      render_hook(lv, "invite", %{"id" => foreign.id})

      assert has_element?(lv, "#flash-error", "This client no longer exists.")
      refute Client.portal_on?(Clients.get_client(other, foreign.id))
      to = [{"", foreign.email}]
      refute_received {:email, %{to: ^to}}
    end

    test "archived clients have no Invite button", %{conn: conn, scope: scope} do
      {:ok, archived} = Clients.archive_client(scope, client_fixture(scope))
      {:ok, lv, _html} = live(conn, ~p"/clients?show=archived")

      assert has_element?(lv, "#client-portal-#{archived.id}", "Off")
      refute has_element?(lv, "#invite-client-#{archived.id}")
    end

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
