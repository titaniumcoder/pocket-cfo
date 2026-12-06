defmodule PocketCfoV2.ClientsTest do
  use PocketCfoV2.DataCase, async: true

  import PocketCfoV2.AccountsFixtures
  import PocketCfoV2.ClientsFixtures

  alias PocketCfoV2.Accounts.Scope
  alias PocketCfoV2.Clients
  alias PocketCfoV2.Clients.Client
  alias PocketCfoV2.Portal

  setup do
    %{scope: Scope.for_user(user_fixture()), other: Scope.for_user(user_fixture())}
  end

  describe "list_clients/1" do
    test "the company's clients, by name ignoring case", %{scope: scope} do
      zeta = client_fixture(scope, %{legal_name: "Zeta AG"})
      alpha = client_fixture(scope, %{legal_name: "alpha GmbH"})
      beta = client_fixture(scope, %{legal_name: "Beta SA"})

      assert Enum.map(Clients.list_clients(scope), & &1.id) == [alpha.id, beta.id, zeta.id]
    end

    test "no clients yet is an empty list", %{scope: scope} do
      assert Clients.list_clients(scope) == []
    end

    test "archived clients are listed only with archived: true", %{scope: scope} do
      active = client_fixture(scope, %{legal_name: "Active AG"})
      {:ok, archived} = Clients.archive_client(scope, client_fixture(scope))

      assert Enum.map(Clients.list_clients(scope), & &1.id) == [active.id]
      assert Enum.map(Clients.list_clients(scope, archived: true), & &1.id) == [archived.id]
    end
  end

  describe "archive_client/2 and restore_client/2" do
    test "archiving sets archived_at, restoring clears it", %{scope: scope} do
      client = client_fixture(scope)

      assert {:ok, archived} = Clients.archive_client(scope, client)
      assert %DateTime{} = archived.archived_at
      assert Clients.get_client(scope, client.id).archived_at == archived.archived_at

      assert {:ok, restored} = Clients.restore_client(scope, archived)
      assert restored.archived_at == nil
    end

    test "an archived client keeps its contact email to itself", %{scope: scope} do
      {:ok, archived} = Clients.archive_client(scope, client_fixture(scope))

      assert {:error, changeset} =
               Clients.create_client(scope, valid_client_attributes(%{email: archived.email}))

      assert errors_on(changeset)[:email]
    end
  end

  describe "invite_client/3" do
    test "a new client's portal is off; inviting turns it on", %{scope: scope} do
      client = client_fixture(scope)
      refute Client.portal_on?(client)

      assert {:ok, invited} = Clients.invite_client(scope, client, & &1)
      assert Client.portal_on?(invited)
      assert Client.portal_on?(Clients.get_client(scope, client.id))
    end

    test "inviting mails a sign-in link to the contact email", %{scope: scope} do
      client = client_fixture(scope, %{legal_name: "Globex Ltd", email: "ap@globex.example"})
      {:ok, _} = Clients.invite_client(scope, client, &"https://cfo.test/portal/log-in/#{&1}")

      assert_received {:email, %{to: [{"", "ap@globex.example"}]} = email}
      assert email.reply_to == {"", scope.user.email}
      assert email.text_body =~ "Hello Globex Ltd"
      assert email.text_body =~ "This link is valid for 14 days."
      assert email.text_body =~ "ask #{scope.user.email} to invite you again"
      [_, token] = Regex.run(~r{https://cfo.test/portal/log-in/([\w-]+)}, email.text_body)
      assert Portal.get_client_by_invite_token(token).id == client.id
      refute_received {:email, %{to: [{"", "ap@globex.example"}]}}
    end

    test "inviting again is allowed and replaces the earlier link", %{scope: scope} do
      {:ok, client} = Clients.invite_client(scope, client_fixture(scope), & &1)
      to = [{"", client.email}]
      assert_received {:email, %{to: ^to, text_body: first}}

      assert {:ok, again} = Clients.invite_client(scope, client, & &1)
      assert Client.portal_on?(again)
      assert_received {:email, %{to: ^to, text_body: second}}

      [first, second] = Enum.map([first, second], &link_token/1)
      assert Portal.get_client_by_invite_token(first) == nil
      assert Portal.get_client_by_invite_token(second).id == client.id
    end

    test "an archived client cannot be invited and gets no mail", %{scope: scope} do
      {:ok, archived} = Clients.archive_client(scope, client_fixture(scope))
      assert {:error, :archived} = Clients.invite_client(scope, archived, & &1)
      refute Client.portal_on?(Clients.get_client(scope, archived.id))
      to = [{"", archived.email}]
      refute_received {:email, %{to: ^to}}
    end
  end

  # the url function in these tests is the identity: the link is the bare token
  defp link_token(body) do
    body |> String.split("\n", trim: true) |> Enum.find(&(&1 =~ ~r/^[\w-]{43}$/))
  end

  describe "delete_client/2" do
    test "removes the client", %{scope: scope} do
      client = client_fixture(scope)
      assert :ok = Clients.delete_client(scope, client)
      assert Clients.get_client(scope, client.id) == nil
    end

    test "an archived client can be deleted too", %{scope: scope} do
      {:ok, archived} = Clients.archive_client(scope, client_fixture(scope))
      assert :ok = Clients.delete_client(scope, archived)
      assert Clients.get_client(scope, archived.id) == nil
    end

    test "an already deleted client is not found", %{scope: scope} do
      client = client_fixture(scope)
      :ok = Clients.delete_client(scope, client)
      assert {:error, :not_found} = Clients.delete_client(scope, client)
    end
  end

  describe "create_client/2" do
    test "sets the company from the scope, never from the attributes", %{
      scope: scope,
      other: other
    } do
      client = client_fixture(scope, %{user_id: other.user.id})
      assert client.user_id == scope.user.id
    end

    test "payment terms default to 30 days when not given", %{
      scope: scope
    } do
      attrs = valid_client_attributes() |> Map.delete(:payment_terms_days)
      {:ok, client} = Clients.create_client(scope, attrs)
      assert client.payment_terms_days == 30
    end

    test "invoice language defaults to English and the second language prints", %{
      scope: scope
    } do
      attrs = valid_client_attributes() |> Map.drop([:language, :print_second_language])
      {:ok, client} = Clients.create_client(scope, attrs)
      assert client.language == "en"
      assert client.print_second_language
    end

    test "the second language can be switched off for a client", %{scope: scope} do
      refute client_fixture(scope, %{print_second_language: false}).print_second_language
    end

    test "Romanian and Polish are invoice languages", %{scope: scope} do
      assert client_fixture(scope, %{language: "ro"}).language == "ro"
      assert client_fixture(scope, %{language: "pl"}).language == "pl"
    end

    test "trims text and upper-cases country, tax id and VAT id", %{scope: scope} do
      client =
        client_fixture(scope, %{
          legal_name: "  Acme  ",
          country_code: "at",
          tax_id: " che-123.456.789 ",
          vat_id: " atu12345678 ",
          billing_email: " billing@example.com "
        })

      assert client.legal_name == "Acme"
      assert client.country_code == "AT"
      assert client.tax_id == "CHE-123.456.789"
      assert client.vat_id == "ATU12345678"
      assert client.billing_email == "billing@example.com"
    end

    test "requires name, city, country, contact email and payment terms", %{scope: scope} do
      {:error, changeset} = Clients.create_client(scope, %{payment_terms_days: nil})

      for field <- ~w(legal_name city country_code payment_terms_days email)a do
        assert "can't be blank" in errors_on(changeset)[field], "#{field} should be required"
      end

      for field <- ~w(address_line1 address_line2 postal_code)a do
        refute errors_on(changeset)[field], "#{field} should be optional"
      end
    end

    test "saves a client with only city and country", %{scope: scope} do
      attrs = valid_client_attributes(%{address_line1: "", postal_code: ""})
      assert {:ok, client} = Clients.create_client(scope, attrs)
      assert {client.address_line1, client.postal_code} == {nil, nil}
      assert {client.city, client.country_code} == {"Vienna", "AT"}
    end

    test "street and postal code can be emptied on edit", %{scope: scope} do
      client = client_fixture(scope)

      assert {:ok, client} =
               Clients.update_client(scope, client, %{address_line1: "", postal_code: ""})

      assert {client.address_line1, client.postal_code} == {nil, nil}
    end

    test "tax id, VAT id and billing email can be emptied", %{scope: scope} do
      client =
        client_fixture(scope, %{
          tax_id: "CHE-123.456.789",
          vat_id: "ATU12345678",
          billing_email: "billing@example.com"
        })

      assert {:ok, client} =
               Clients.update_client(scope, client, %{tax_id: "", vat_id: "", billing_email: ""})

      assert {client.tax_id, client.vat_id, client.billing_email} == {nil, nil, nil}
    end

    test "refuses unknown countries and languages", %{scope: scope} do
      {:error, changeset} =
        Clients.create_client(
          scope,
          valid_client_attributes(%{country_code: "XX", language: "it"})
        )

      assert errors_on(changeset)[:country_code]
      assert errors_on(changeset)[:language]
    end

    test "payment terms are 0 to 365 days", %{scope: scope} do
      assert {:ok, _} =
               Clients.create_client(scope, valid_client_attributes(%{payment_terms_days: 0}))

      for days <- [-1, 366] do
        {:error, changeset} =
          Clients.create_client(scope, valid_client_attributes(%{payment_terms_days: days}))

        assert errors_on(changeset)[:payment_terms_days]
      end
    end

    test "emails must be one bare address", %{scope: scope} do
      for bad <- ["not-an-email", "a@b.com, c@d.com", "a b@c.com"] do
        {:error, changeset} =
          Clients.create_client(scope, valid_client_attributes(%{email: bad, billing_email: bad}))

        assert errors_on(changeset)[:email], "#{bad} accepted as email"
        assert errors_on(changeset)[:billing_email], "#{bad} accepted as billing email"
      end
    end

    test "the contact email is unique per company, ignoring case", %{scope: scope, other: other} do
      client_fixture(scope, %{email: "Anna@Example.com"})

      {:error, changeset} =
        Clients.create_client(scope, valid_client_attributes(%{email: "anna@example.com"}))

      assert "another client already uses this email" in errors_on(changeset)[:email]
      assert %Client{} = client_fixture(other, %{email: "anna@example.com"})
    end

    test "the billing email may be shared", %{scope: scope} do
      client_fixture(scope, %{billing_email: "ap@example.com"})
      assert %Client{} = client_fixture(scope, %{billing_email: "ap@example.com"})
    end
  end

  describe "update_client/3" do
    test "changes fields", %{scope: scope} do
      client = client_fixture(scope)

      {:ok, updated} = Clients.update_client(scope, client, %{legal_name: "Renamed AG"})

      assert updated.legal_name == "Renamed AG"
    end

    test "keeps its own contact email without a uniqueness error", %{scope: scope} do
      client = client_fixture(scope)
      assert {:ok, _} = Clients.update_client(scope, client, %{email: client.email})
    end
  end

  describe "tenancy" do
    test "another company does not see a client in its list", %{scope: scope, other: other} do
      client = client_fixture(scope)
      own = client_fixture(other)

      assert Enum.map(Clients.list_clients(other), & &1.id) == [own.id]
      assert Enum.map(Clients.list_clients(scope), & &1.id) == [client.id]
    end

    test "another company cannot read a client", %{scope: scope, other: other} do
      client = client_fixture(scope)
      assert Clients.get_client(scope, client.id).id == client.id
      assert Clients.get_client(other, client.id) == nil
    end

    test "another company cannot change a client", %{scope: scope, other: other} do
      client = client_fixture(scope)

      assert {:error, :not_found} =
               Clients.update_client(other, client, %{legal_name: "Hijacked"})

      assert Clients.get_client(scope, client.id).legal_name == client.legal_name
    end

    test "another company cannot archive or restore a client", %{scope: scope, other: other} do
      client = client_fixture(scope)
      assert {:error, :not_found} = Clients.archive_client(other, client)
      assert Clients.get_client(scope, client.id).archived_at == nil

      {:ok, archived} = Clients.archive_client(scope, client)
      assert {:error, :not_found} = Clients.restore_client(other, archived)
      assert Clients.get_client(scope, client.id).archived_at != nil
    end

    test "another company cannot invite a client", %{scope: scope, other: other} do
      client = client_fixture(scope)
      assert {:error, :not_found} = Clients.invite_client(other, client, & &1)
      refute Client.portal_on?(Clients.get_client(scope, client.id))
      to = [{"", client.email}]
      refute_received {:email, %{to: ^to}}
    end

    test "another company cannot delete a client", %{scope: scope, other: other} do
      client = client_fixture(scope)
      assert {:error, :not_found} = Clients.delete_client(other, client)
      assert Clients.get_client(scope, client.id)
    end

    test "another company's archived clients are not in its archived list", %{
      scope: scope,
      other: other
    } do
      {:ok, _} = Clients.archive_client(scope, client_fixture(scope))
      assert Clients.list_clients(other, archived: true) == []
    end

    test "an id that is not a UUID is not found", %{scope: scope} do
      client_fixture(scope)
      assert Clients.get_client(scope, "1") == nil
      assert Clients.get_client(scope, "1; drop table clients") == nil
      assert Clients.get_client(scope, "abc") == nil
      assert Clients.get_client(scope, Ecto.UUID.generate()) == nil
    end

    test "ids are UUIDs, so they say nothing about how many clients exist", %{scope: scope} do
      client = client_fixture(scope)
      assert {:ok, _} = Ecto.UUID.cast(client.id)
    end
  end
end
