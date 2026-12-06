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

  # :set puts the first use `minutes` ago; :shift moves it `minutes` further back
  defp used_minutes_ago(client, minutes, how \\ :set) do
    query = from(t in ClientToken, where: t.client_id == ^client.id and t.context == "invite")

    used_at =
      case how do
        :set -> DateTime.add(DateTime.utc_now(:second), -minutes, :minute)
        :shift -> DateTime.add(Repo.one!(select(query, [t], t.used_at)), -minutes, :minute)
      end

    Repo.update_all(query, set: [used_at: used_at])
  end

  describe "invitation tokens" do
    test "a used token keeps working for 5 minutes, then no longer", %{client: client} do
      token = Portal.create_invite_token(client)

      assert {:ok, signed_in} = Portal.use_invite_token(token)
      assert signed_in.id == client.id
      assert {:ok, _} = Portal.use_invite_token(token)

      used_minutes_ago(client, 4)
      assert {:ok, _} = Portal.use_invite_token(token)

      used_minutes_ago(client, 6)
      assert Portal.use_invite_token(token) == :error
      assert Portal.get_client_by_invite_token(token) == nil
    end

    test "using a token again keeps its first use time", %{client: client} do
      token = Portal.create_invite_token(client)
      {:ok, _} = Portal.use_invite_token(token)
      used_minutes_ago(client, 4)

      {:ok, _} = Portal.use_invite_token(token)
      used_minutes_ago(client, 2, :shift)
      assert Portal.use_invite_token(token) == :error
    end

    test "looking at a token does not use it up", %{client: client} do
      token = Portal.create_invite_token(client)

      assert Portal.get_client_by_invite_token(token).id == client.id
      assert Portal.get_client_by_invite_token(token).id == client.id
      assert Repo.get_by!(ClientToken, client_id: client.id, context: "invite").used_at == nil
    end

    test "a new invitation replaces the earlier link", %{client: client} do
      old = Portal.create_invite_token(client)
      new = Portal.create_invite_token(client)

      assert Portal.use_invite_token(old) == :error
      assert {:ok, _} = Portal.use_invite_token(new)
    end

    test "the link expires after 7 days", %{client: client} do
      token = Portal.create_invite_token(client)
      age_tokens(client, 8)
      assert Portal.use_invite_token(token) == :error
    end

    test "the link stops working when the contact email changes", %{
      scope: scope,
      client: client
    } do
      token = Portal.create_invite_token(client)
      {:ok, _} = Clients.update_client(scope, client, %{email: "new@example.com"})
      assert Portal.use_invite_token(token) == :error
    end

    test "the link stops working when the client is archived", %{scope: scope, client: client} do
      token = Portal.create_invite_token(client)
      {:ok, _} = Clients.archive_client(scope, client)
      assert Portal.use_invite_token(token) == :error
    end

    test "garbage is not a token" do
      assert Portal.use_invite_token("not a token!") == :error
      assert Portal.use_invite_token(Base.url_encode64("x", padding: false)) == :error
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

      {:ok, signed_in} = Portal.use_invite_token(Portal.create_invite_token(other))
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
