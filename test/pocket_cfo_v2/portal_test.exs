defmodule PocketCfoV2.PortalTest do
  use PocketCfoV2.DataCase, async: true

  import PocketCfoV2.AccountsFixtures
  import PocketCfoV2.ClientsFixtures

  alias PocketCfoV2.Accounts.Scope
  alias PocketCfoV2.Clients
  alias PocketCfoV2.Portal
  alias PocketCfoV2.Portal.ClientToken

  setup do
    scope = Scope.for_user(user_fixture())
    {:ok, client} = Clients.invite_client(scope, client_fixture(scope), & &1)
    %{scope: scope, client: client}
  end

  defp age_tokens(client, days) do
    from(t in ClientToken, where: t.client_id == ^client.id)
    |> Repo.update_all(set: [inserted_at: DateTime.add(DateTime.utc_now(:second), -days, :day)])
  end

  describe "deliver_login_links/2" do
    # the invitation in setup made a token just now; age it past the throttle
    setup %{client: client} do
      age_tokens(client, 1)
      :ok
    end

    defp links_to(email) do
      receive_links(email, [])
    end

    defp receive_links(email, acc) do
      receive do
        {:email, %{to: [{"", ^email}], subject: "Your link to " <> _} = mail} ->
          receive_links(email, [mail | acc])
      after
        0 -> Enum.reverse(acc)
      end
    end

    test "mails a link that signs the client in", %{client: client} do
      :ok = Portal.deliver_login_links(client.email, &"https://cfo.test/l/#{&1}")

      assert [mail] = links_to(client.email)
      assert mail.text_body =~ "Hello #{client.legal_name}"
      assert mail.text_body =~ "valid for 14 days"
      [_, token] = Regex.run(~r{https://cfo.test/l/([\w-]+)}, mail.text_body)
      assert Portal.get_client_by_invite_token(token).id == client.id
    end

    test "ignores case and spaces in the address", %{client: client} do
      :ok = Portal.deliver_login_links("  " <> String.upcase(client.email) <> " ", & &1)
      assert [_] = links_to(client.email)
    end

    test "a client of two companies gets one mail per company, each in its name", %{
      scope: scope,
      client: client
    } do
      other_owner = user_fixture()
      other_scope = Scope.for_user(other_owner)

      {:ok, other} =
        Clients.invite_client(
          other_scope,
          client_fixture(other_scope, %{email: client.email}),
          & &1
        )

      age_tokens(other, 1)

      :ok = Portal.deliver_login_links(client.email, & &1)

      mails = links_to(client.email)

      assert Enum.sort(Enum.map(mails, & &1.subject)) ==
               Enum.sort(
                 for owner <- [scope.user, other_owner],
                     do: "Your link to #{owner.email}'s portal"
               )

      ids =
        for mail <- mails do
          token = mail.text_body |> String.split("\n") |> Enum.find(&(&1 =~ ~r/^[\w-]{43}$/))
          Portal.get_client_by_invite_token(token).id
        end

      assert Enum.sort(ids) == Enum.sort([client.id, other.id])
    end

    test "the new link replaces the earlier one", %{client: client} do
      old = Portal.create_invite_token(client)
      age_tokens(client, 1)

      :ok = Portal.deliver_login_links(client.email, & &1)

      assert [_] = links_to(client.email)
      assert Portal.get_client_by_invite_token(old) == nil
    end

    test "at most one link per client per minute", %{client: client} do
      :ok = Portal.deliver_login_links(client.email, & &1)
      :ok = Portal.deliver_login_links(client.email, & &1)
      assert [_] = links_to(client.email)
    end

    test "no mail for a client never invited, an archived one or an unknown address", %{
      scope: scope,
      client: client
    } do
      never = client_fixture(scope, %{email: "never@example.com"})
      {:ok, _} = Clients.archive_client(scope, client)

      for email <- [never.email, client.email, "nobody@example.com"] do
        :ok = Portal.deliver_login_links(email, & &1)
        assert links_to(email) == []
      end
    end
  end

  describe "invitation tokens" do
    test "the link signs its client in as often as it is opened", %{client: client} do
      token = Portal.create_invite_token(client)

      assert Portal.get_client_by_invite_token(token).id == client.id
      assert Portal.get_client_by_invite_token(token).id == client.id

      age_tokens(client, 13)
      assert Portal.get_client_by_invite_token(token).id == client.id
    end

    test "a new invitation replaces the earlier link", %{client: client} do
      old = Portal.create_invite_token(client)
      new = Portal.create_invite_token(client)

      assert Portal.get_client_by_invite_token(old) == nil
      assert Portal.get_client_by_invite_token(new)
    end

    test "the link expires 14 days after it was sent", %{client: client} do
      token = Portal.create_invite_token(client)
      age_tokens(client, 15)
      assert Portal.get_client_by_invite_token(token) == nil
    end

    test "the link stops working when the contact email changes", %{
      scope: scope,
      client: client
    } do
      token = Portal.create_invite_token(client)
      {:ok, _} = Clients.update_client(scope, client, %{email: "new@example.com"})
      assert Portal.get_client_by_invite_token(token) == nil
    end

    test "the link stops working when the client is archived", %{scope: scope, client: client} do
      token = Portal.create_invite_token(client)
      {:ok, _} = Clients.archive_client(scope, client)
      assert Portal.get_client_by_invite_token(token) == nil
    end

    test "garbage is not a token" do
      assert Portal.get_client_by_invite_token("not a token!") == nil
      assert Portal.get_client_by_invite_token(Base.url_encode64("x", padding: false)) == nil
    end
  end

  describe "sessions" do
    test "a session token finds its client until it is deleted", %{client: client} do
      token = Portal.create_session_token(client)
      assert Portal.get_client_by_session_token(token).id == client.id

      :ok = Portal.delete_session_token(token)
      assert Portal.get_client_by_session_token(token) == nil
    end

    test "a session lasts 14 days", %{client: client} do
      token = Portal.create_session_token(client)
      age_tokens(client, 15)
      assert Portal.get_client_by_session_token(token) == nil
    end

    test "an archived client's session ends", %{scope: scope, client: client} do
      token = Portal.create_session_token(client)
      {:ok, _} = Clients.archive_client(scope, client)
      assert Portal.get_client_by_session_token(token) == nil
    end

    test "a deleted client's tokens go with it", %{scope: scope, client: client} do
      token = Portal.create_session_token(client)
      :ok = Clients.delete_client(scope, client)
      assert Portal.get_client_by_session_token(token) == nil
    end
  end

  describe "tenancy" do
    test "a token only ever reaches its own client", %{client: client} do
      other_scope = Scope.for_user(user_fixture())
      {:ok, other} = Clients.invite_client(other_scope, client_fixture(other_scope), & &1)

      signed_in = Portal.get_client_by_invite_token(Portal.create_invite_token(other))
      assert signed_in.id == other.id

      session = Portal.create_session_token(client)
      assert Portal.get_client_by_session_token(session).id == client.id
    end

    test "a client whose portal is off gets no session", %{scope: scope} do
      not_invited = client_fixture(scope)
      token = Portal.create_session_token(not_invited)
      assert Portal.get_client_by_session_token(token) == nil
    end
  end
end
