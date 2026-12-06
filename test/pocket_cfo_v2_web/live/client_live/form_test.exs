defmodule PocketCfoV2Web.ClientLive.FormTest do
  use PocketCfoV2Web.ConnCase, async: true

  import Ecto.Query
  import Phoenix.LiveViewTest
  import PocketCfoV2.AccountsFixtures
  import PocketCfoV2.ClientsFixtures

  alias PocketCfoV2.Accounts.Scope
  alias PocketCfoV2.Clients
  alias PocketCfoV2.Clients.Client
  alias PocketCfoV2.Repo

  @valid %{
    legal_name: "Globex Ltd",
    address_line1: "1 Market Street",
    postal_code: "EC1A 1BB",
    city: "London",
    country_code: "GB",
    email: "ap@globex.example",
    language: "en",
    payment_terms_days: "21"
  }

  describe "signed out" do
    test "both pages send you to sign in", %{conn: conn} do
      assert {:error, {:redirect, %{to: "/users/log-in"}}} = live(conn, ~p"/clients/new")

      assert {:error, {:redirect, %{to: "/users/log-in"}}} =
               live(conn, ~p"/clients/#{Ecto.UUID.generate()}/edit")
    end
  end

  describe "new client" do
    setup :register_and_log_in_user

    test "a new client has no Portal card yet", %{conn: conn} do
      {:ok, lv, _html} = live(conn, ~p"/clients/new")
      refute has_element?(lv, "#client-portal")
    end

    test "creates the client and goes to its page", %{
      conn: conn,
      scope: scope
    } do
      {:ok, lv, _html} = live(conn, ~p"/clients/new")

      lv |> form("#client-form", client: @valid) |> render_submit()

      [client] = clients_of(scope)
      flash = assert_redirect(lv, "/clients/#{client.id}")
      assert flash["info"] == "Globex Ltd created."
      assert client.legal_name == "Globex Ltd"
      assert client.payment_terms_days == 21
    end

    test "starts on English and saves the second-language switch", %{conn: conn, scope: scope} do
      {:ok, lv, _html} = live(conn, ~p"/clients/new")

      assert has_element?(lv, "#client_language option[value=en][selected]")

      lv
      |> form("#client-form", client: Map.put(@valid, :print_second_language, "false"))
      |> render_submit()

      assert [%Client{print_second_language: false}] = clients_of(scope)
    end

    test "choosing a country preselects its invoice language", %{conn: conn} do
      {:ok, lv, _html} = live(conn, ~p"/clients/new")

      lv
      |> form("#client-form", client: %{country_code: "CH"})
      |> render_change(%{"_target" => ["client", "country_code"]})

      assert has_element?(lv, "#client_language option[value=de][selected]")

      lv
      |> form("#client-form", client: %{country_code: "JP"})
      |> render_change(%{"_target" => ["client", "country_code"]})

      assert has_element?(lv, "#client_language option[value=en][selected]")
    end

    test "saves a client with only city and country", %{conn: conn, scope: scope} do
      {:ok, lv, _html} = live(conn, ~p"/clients/new")

      no_street = %{address_line1: "", postal_code: ""}
      lv |> form("#client-form", client: Map.merge(@valid, no_street)) |> render_submit()

      [client] = clients_of(scope)
      assert_redirect(lv, "/clients/#{client.id}")
      assert {client.address_line1, client.postal_code} == {nil, nil}
      assert {client.city, client.country_code} == {"London", "GB"}
    end

    test "shows what is missing and saves nothing", %{conn: conn, scope: scope} do
      {:ok, lv, _html} = live(conn, ~p"/clients/new")

      lv
      |> form("#client-form", client: %{@valid | legal_name: "", email: "nope"})
      |> render_submit()

      assert has_element?(lv, "#client-form p", "can't be blank")
      assert has_element?(lv, "#client-form p", "must be one email address")
      assert clients_of(scope) == []
    end

    test "refuses a contact email another client already has", %{conn: conn, scope: scope} do
      client_fixture(scope, %{email: "AP@globex.example"})
      {:ok, lv, _html} = live(conn, ~p"/clients/new")

      lv |> form("#client-form", client: @valid) |> render_submit()

      assert has_element?(lv, "#client-form p", "another client already uses this email")
      assert length(clients_of(scope)) == 1
    end

    test "Cancel goes back to the clients", %{conn: conn} do
      {:ok, lv, _html} = live(conn, ~p"/clients/new")
      assert has_element?(lv, ~s|#cancel-client[href="/clients"]|)
    end

    test "the legal name is focused when the form opens", %{conn: conn} do
      {:ok, lv, _html} = live(conn, ~p"/clients/new")
      assert has_element?(lv, "#client_legal_name[phx-mounted*='focus']")
    end

    test "validates while typing", %{conn: conn} do
      {:ok, lv, _html} = live(conn, ~p"/clients/new")

      lv |> form("#client-form", client: %{payment_terms_days: "400"}) |> render_change()

      assert has_element?(lv, "#client-form p", "must be less than or equal to 365")
    end
  end

  describe "edit client" do
    setup :register_and_log_in_user

    test "saves changes and goes to the client's page", %{
      conn: conn,
      scope: scope
    } do
      client = client_fixture(scope, %{legal_name: "Old Name"})
      {:ok, lv, _html} = live(conn, ~p"/clients/#{client}/edit")

      lv |> form("#client-form", client: %{legal_name: "New Name"}) |> render_submit()

      flash = assert_redirect(lv, "/clients/#{client.id}")
      assert flash["info"] == "Changes saved."
      updated = Clients.get_client(scope, client.id)
      assert updated.legal_name == "New Name"
    end

    test "the Portal card invites the client", %{conn: conn, scope: scope} do
      client = client_fixture(scope)
      {:ok, lv, _html} = live(conn, ~p"/clients/#{client}/edit")
      assert has_element?(lv, "#client-portal-state", "Off")

      lv |> element("#invite-client", "Invite to portal") |> render_click()

      assert has_element?(lv, "#flash-info", "Invitation sent to #{client.email}.")
      assert has_element?(lv, "#client-portal-state", "On: invited")
      assert has_element?(lv, "#invite-client", "Invite again")
      assert Client.portal_on?(Clients.get_client(scope, client.id))

      to = [{"", client.email}]
      assert_received {:email, %{to: ^to} = email}
      assert email.text_body =~ "/portal/log-in/"
    end

    test "an archived client has no Invite button", %{conn: conn, scope: scope} do
      {:ok, client} = Clients.archive_client(scope, client_fixture(scope))
      {:ok, lv, _html} = live(conn, ~p"/clients/#{client}/edit")

      assert has_element?(lv, "#client-portal-state", "Off")
      refute has_element?(lv, "#invite-client")
    end

    test "Cancel goes back to the client's page", %{conn: conn, scope: scope} do
      client = client_fixture(scope)
      {:ok, lv, _html} = live(conn, ~p"/clients/#{client}/edit")
      assert has_element?(lv, ~s|#cancel-client[href="/clients/#{client.id}"]|)
    end

    test "another company's client is not found", %{conn: conn} do
      other = Scope.for_user(user_fixture())
      client = client_fixture(other)

      assert_raise Ecto.NoResultsError, fn -> live(conn, ~p"/clients/#{client}/edit") end
    end

    test "an unknown id is not found", %{conn: conn} do
      assert_raise Ecto.NoResultsError, fn ->
        live(conn, ~p"/clients/#{Ecto.UUID.generate()}/edit")
      end

      assert_raise Ecto.NoResultsError, fn -> live(conn, ~p"/clients/1/edit") end
      assert_raise Ecto.NoResultsError, fn -> live(conn, ~p"/clients/abc/edit") end
    end
  end

  defp clients_of(scope) do
    Repo.all(from c in Client, where: c.user_id == ^scope.user.id)
  end
end
