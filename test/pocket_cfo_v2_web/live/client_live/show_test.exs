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

    test "a client without an address says so", %{conn: conn, scope: scope} do
      client =
        client_fixture(scope, %{
          address_line1: nil,
          postal_code: nil,
          city: nil,
          country_code: nil
        })

      {:ok, lv, _html} = live(conn, ~p"/clients/#{client}")

      assert has_element?(lv, "#client-no-address", "No address")
      refute has_element?(lv, "#client-country")
    end

    test "part of an address shows only that part", %{conn: conn, scope: scope} do
      client = client_fixture(scope, %{address_line1: nil, postal_code: nil, city: nil})

      {:ok, lv, _html} = live(conn, ~p"/clients/#{client}")

      assert has_element?(lv, "#client-country", "Austria")
      refute has_element?(lv, "#client-no-address")
    end

    test "shows everything the company keeps about the client", %{conn: conn, scope: scope} do
      client =
        client_fixture(scope, %{
          legal_name: "Globex AG",
          address_line2: "Building C",
          country_code: "CH",
          language: "fr",
          payment_terms_days: 21,
          billing_email: "ap@globex.example",
          tax_id: "CHE-123.456.789",
          vat_id: "CHE123456789MWST",
          print_second_language: false
        })

      {:ok, lv, _html} = live(conn, ~p"/clients/#{client}")

      assert has_element?(lv, "#client-name", "Globex AG")
      assert has_element?(lv, "#client-address", "Building C")
      assert has_element?(lv, "#client-country", "Switzerland")
      assert has_element?(lv, "#client-email", client.email)
      assert has_element?(lv, "#client-billing-email", "ap@globex.example")
      assert has_element?(lv, "#client-language", "French")
      refute has_element?(lv, "input#client-own-language[checked]")
      assert has_element?(lv, "#client-payment-terms", "21 days")
      assert has_element?(lv, "#client-tax-id", "CHE-123.456.789")
      assert has_element?(lv, "#client-vat-id", "CHE123456789MWST")
    end

    test "shows empty optional fields as such", %{conn: conn, scope: scope} do
      client = client_fixture(scope, %{payment_terms_days: 0})
      {:ok, lv, _html} = live(conn, ~p"/clients/#{client}")

      assert has_element?(lv, "#client-billing-email", "same as contact email")
      assert has_element?(lv, "#client-tax-id", "none")
      assert has_element?(lv, "#client-vat-id", "none")
      assert has_element?(lv, "#client-payment-terms", "due on receipt")
      assert has_element?(lv, "input#client-own-language[checked][disabled]")
    end

    test "the page shows contact and invoices; the rest sits in a closed sidebar", %{
      conn: conn,
      scope: scope
    } do
      {:ok, lv, _html} = live(conn, ~p"/clients/#{client_fixture(scope)}")

      assert has_element?(lv, "#client-contact")
      assert has_element?(lv, "#client-invoices")
      assert has_element?(lv, "#client-details.hidden [role=dialog]")

      for section <- ~w(client-invoicing client-address client-tax-ids) do
        assert has_element?(lv, "#client-details-panel ##{section}")
      end

      assert has_element?(lv, ~s|#open-client-details[aria-controls="client-details"]|)
      assert has_element?(lv, "#client-details-close")
    end

    test "has an empty Invoices card", %{conn: conn, scope: scope} do
      {:ok, lv, _html} = live(conn, ~p"/clients/#{client_fixture(scope)}")

      assert has_element?(lv, "#client-invoices h2", "Invoices")
      refute has_element?(lv, "#client-invoices li")
      refute has_element?(lv, "#client-invoices table")
    end

    test "Edit opens the form, and saving comes back here", %{conn: conn, scope: scope} do
      client = client_fixture(scope)
      {:ok, lv, _html} = live(conn, ~p"/clients/#{client}")

      {:ok, form, _html} =
        lv |> element("#edit-client") |> render_click() |> follow_redirect(conn)

      {:ok, show, _html} =
        form
        |> form("#client-form", client: %{legal_name: "Renamed AG"})
        |> render_submit()
        |> follow_redirect(conn, ~p"/clients/#{client}")

      assert has_element?(show, "#client-name", "Renamed AG")
      assert has_element?(show, "#flash-info", "Changes saved.")
    end

    test "links back to the clients", %{conn: conn, scope: scope} do
      {:ok, lv, _html} = live(conn, ~p"/clients/#{client_fixture(scope)}")
      assert has_element?(lv, ~s|#back-to-clients[href="/clients"]|)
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
