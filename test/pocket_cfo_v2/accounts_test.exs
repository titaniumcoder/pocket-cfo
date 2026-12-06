defmodule PocketCfoV2.AccountsTest do
  use PocketCfoV2.DataCase

  alias PocketCfoV2.Accounts.Scope

  alias PocketCfoV2.Accounts

  import PocketCfoV2.AccountsFixtures
  alias PocketCfoV2.Accounts.{User, UserIdentity, UserToken}

  describe "get_user_by_email/1" do
    test "does not return the user if the email does not exist" do
      refute Accounts.get_user_by_email("unknown@example.com")
    end

    test "returns the user if the email exists" do
      %{id: id} = user = user_fixture()
      assert %User{id: ^id} = Accounts.get_user_by_email(user.email)
    end
  end

  describe "get_user!/1" do
    test "raises if id is invalid" do
      assert_raise Ecto.NoResultsError, fn ->
        Accounts.get_user!(Ecto.UUID.generate())
      end
    end

    test "returns the user with the given id" do
      %{id: id} = user = user_fixture()
      assert %User{id: ^id} = Accounts.get_user!(user.id)
    end
  end

  describe "register_user/1" do
    test "requires email to be set" do
      {:error, changeset} = Accounts.register_user(%{})

      assert %{email: ["can't be blank"]} = errors_on(changeset)
    end

    test "validates email when given" do
      {:error, changeset} = Accounts.register_user(%{email: "not valid"})

      assert %{email: ["must have the @ sign and no spaces"]} = errors_on(changeset)
    end

    test "validates maximum values for email for security" do
      too_long = String.duplicate("db", 100)
      {:error, changeset} = Accounts.register_user(%{email: too_long})
      assert "should be at most 160 character(s)" in errors_on(changeset).email
    end

    test "validates email uniqueness" do
      %{email: email} = user_fixture()
      {:error, changeset} = Accounts.register_user(%{email: email})
      assert "has already been taken" in errors_on(changeset).email

      # Now try with the uppercased email too, to check that email case is ignored.
      {:error, changeset} = Accounts.register_user(%{email: String.upcase(email)})
      assert "has already been taken" in errors_on(changeset).email
    end

    test "registers users without password" do
      email = unique_user_email()
      {:ok, user} = Accounts.register_user(valid_user_attributes(email: email))
      assert user.email == email
      assert is_nil(user.confirmed_at)
    end
  end

  describe "sudo_mode?/2" do
    test "validates the authenticated_at time" do
      now = DateTime.utc_now()

      assert Accounts.sudo_mode?(%User{authenticated_at: DateTime.utc_now()})
      assert Accounts.sudo_mode?(%User{authenticated_at: DateTime.add(now, -19, :minute)})
      refute Accounts.sudo_mode?(%User{authenticated_at: DateTime.add(now, -21, :minute)})

      # minute override
      refute Accounts.sudo_mode?(
               %User{authenticated_at: DateTime.add(now, -11, :minute)},
               -10
             )

      # not authenticated
      refute Accounts.sudo_mode?(%User{})
    end
  end

  describe "change_user_email/3" do
    test "returns a user changeset" do
      assert %Ecto.Changeset{} = changeset = Accounts.change_user_email(%User{})
      assert changeset.required == [:email]
    end
  end

  describe "deliver_user_update_email_instructions/3" do
    setup do
      %{user: user_fixture()}
    end

    test "sends token through notification", %{user: user} do
      token =
        extract_user_token(fn url ->
          Accounts.deliver_user_update_email_instructions(user, "current@example.com", url)
        end)

      {:ok, token} = Base.url_decode64(token, padding: false)
      assert user_token = Repo.get_by(UserToken, token: :crypto.hash(:sha256, token))
      assert user_token.user_id == user.id
      assert user_token.sent_to == user.email
      assert user_token.context == "change:current@example.com"
    end
  end

  describe "update_user_email/2" do
    setup do
      user = unconfirmed_user_fixture()
      email = unique_user_email()

      token =
        extract_user_token(fn url ->
          Accounts.deliver_user_update_email_instructions(%{user | email: email}, user.email, url)
        end)

      %{user: user, token: token, email: email}
    end

    test "updates the email with a valid token", %{user: user, token: token, email: email} do
      assert {:ok, %{email: ^email}} = Accounts.update_user_email(user, token)
      changed_user = Repo.get!(User, user.id)
      assert changed_user.email != user.email
      assert changed_user.email == email
      refute Repo.get_by(UserToken, user_id: user.id)
    end

    test "does not update email with invalid token", %{user: user} do
      assert Accounts.update_user_email(user, "oops") ==
               {:error, :transaction_aborted}

      assert Repo.get!(User, user.id).email == user.email
      assert Repo.get_by(UserToken, user_id: user.id)
    end

    test "does not update email if user email changed", %{user: user, token: token} do
      assert Accounts.update_user_email(%{user | email: "current@example.com"}, token) ==
               {:error, :transaction_aborted}

      assert Repo.get!(User, user.id).email == user.email
      assert Repo.get_by(UserToken, user_id: user.id)
    end

    test "does not update email if token expired", %{user: user, token: token} do
      {1, nil} = Repo.update_all(UserToken, set: [inserted_at: ~N[2020-01-01 00:00:00]])

      assert Accounts.update_user_email(user, token) ==
               {:error, :transaction_aborted}

      assert Repo.get!(User, user.id).email == user.email
      assert Repo.get_by(UserToken, user_id: user.id)
    end
  end

  describe "generate_user_session_token/1" do
    setup do
      %{user: user_fixture()}
    end

    test "generates a token", %{user: user} do
      token = Accounts.generate_user_session_token(user)
      assert user_token = Repo.get_by(UserToken, token: token)
      assert user_token.context == "session"
      assert user_token.authenticated_at != nil

      # Creating the same token for another user should fail
      assert_raise Ecto.ConstraintError, fn ->
        Repo.insert!(%UserToken{
          token: user_token.token,
          user_id: user_fixture().id,
          context: "session"
        })
      end
    end

    test "duplicates the authenticated_at of given user in new token", %{user: user} do
      user = %{user | authenticated_at: DateTime.add(DateTime.utc_now(:second), -3600)}
      token = Accounts.generate_user_session_token(user)
      assert user_token = Repo.get_by(UserToken, token: token)
      assert user_token.authenticated_at == user.authenticated_at
      assert DateTime.compare(user_token.inserted_at, user.authenticated_at) == :gt
    end
  end

  describe "get_user_by_session_token/1" do
    setup do
      user = user_fixture()
      token = Accounts.generate_user_session_token(user)
      %{user: user, token: token}
    end

    test "returns user by token", %{user: user, token: token} do
      assert {session_user, token_inserted_at} = Accounts.get_user_by_session_token(token)
      assert session_user.id == user.id
      assert session_user.authenticated_at != nil
      assert token_inserted_at != nil
    end

    test "does not return user for invalid token" do
      refute Accounts.get_user_by_session_token("oops")
    end

    test "does not return user for expired token", %{token: token} do
      dt = ~N[2020-01-01 00:00:00]
      {1, nil} = Repo.update_all(UserToken, set: [inserted_at: dt, authenticated_at: dt])
      refute Accounts.get_user_by_session_token(token)
    end
  end

  describe "get_user_by_magic_link_token/1" do
    setup do
      user = user_fixture()
      {encoded_token, _hashed_token} = generate_user_magic_link_token(user)
      %{user: user, token: encoded_token}
    end

    test "returns user by token", %{user: user, token: token} do
      assert session_user = Accounts.get_user_by_magic_link_token(token)
      assert session_user.id == user.id
    end

    test "does not return user for invalid token" do
      refute Accounts.get_user_by_magic_link_token("oops")
    end

    test "does not return user for expired token", %{token: token} do
      {1, nil} = Repo.update_all(UserToken, set: [inserted_at: ~N[2020-01-01 00:00:00]])
      refute Accounts.get_user_by_magic_link_token(token)
    end
  end

  describe "login_user_by_magic_link/1" do
    test "confirms user and expires tokens" do
      user = unconfirmed_user_fixture()
      refute user.confirmed_at
      {encoded_token, hashed_token} = generate_user_magic_link_token(user)

      assert {:ok, {user, [%{token: ^hashed_token}]}} =
               Accounts.login_user_by_magic_link(encoded_token)

      assert user.confirmed_at
    end

    test "returns user and (deleted) token for confirmed user" do
      user = user_fixture()
      assert user.confirmed_at
      {encoded_token, _hashed_token} = generate_user_magic_link_token(user)
      assert {:ok, {^user, []}} = Accounts.login_user_by_magic_link(encoded_token)
      # one time use only
      assert {:error, :not_found} = Accounts.login_user_by_magic_link(encoded_token)
    end
  end

  describe "delete_user_session_token/1" do
    test "deletes the token" do
      user = user_fixture()
      token = Accounts.generate_user_session_token(user)
      assert Accounts.delete_user_session_token(token) == :ok
      refute Accounts.get_user_by_session_token(token)
    end
  end

  describe "deliver_login_instructions/2" do
    setup do
      %{user: unconfirmed_user_fixture()}
    end

    test "sends token through notification", %{user: user} do
      token =
        extract_user_token(fn url ->
          Accounts.deliver_login_instructions(user, url)
        end)

      {:ok, token} = Base.url_decode64(token, padding: false)
      assert user_token = Repo.get_by(UserToken, token: :crypto.hash(:sha256, token))
      assert user_token.user_id == user.id
      assert user_token.sent_to == user.email
      assert user_token.context == "login"
    end
  end

  describe "resolve_identity_login/2" do
    defp github_attrs(attrs \\ %{}) do
      Enum.into(attrs, %{
        provider_uid: 4242,
        login: "octocat",
        email: unique_user_email(),
        email_verified: true,
        name: "The Octocat",
        avatar_url: "https://avatars.example.com/u/4242"
      })
    end

    test "creates a confirmed user and identity when no account matches" do
      attrs = github_attrs()
      assert {:ok, %User{} = user} = Accounts.resolve_identity_login("github", attrs)

      assert user.email == attrs.email
      assert user.name == "The Octocat"
      assert user.confirmed_at

      assert [%UserIdentity{provider: "github", provider_uid: "4242", login: "octocat"}] =
               Accounts.list_user_identities(Scope.for_user(user))
    end

    test "reuses the linked user on the next login and refreshes the profile" do
      attrs = github_attrs()
      {:ok, user} = Accounts.resolve_identity_login("github", attrs)

      {:ok, again} =
        Accounts.resolve_identity_login("github", %{
          attrs
          | login: "octo-renamed",
            name: "New Name",
            email: "changed@example.com"
        })

      assert again.id == user.id
      assert again.name == "New Name"
      # the account email is only changed through settings, not by the provider
      assert again.email == attrs.email

      assert [%UserIdentity{login: "octo-renamed"}] =
               Accounts.list_user_identities(Scope.for_user(again))
    end

    test "proposes, but does not make, a link for a matching primary email" do
      existing = user_fixture()

      assert {:link_required, %User{id: id}} =
               Accounts.resolve_identity_login("github", github_attrs(email: existing.email))

      assert id == existing.id
      assert Accounts.list_user_identities(Scope.for_user(existing)) == []
    end

    test "proposes a link for a matching secondary verified email" do
      existing = user_fixture()

      assert {:link_required, %User{id: id}} =
               Accounts.resolve_identity_login(
                 "github",
                 github_attrs(verified_emails: ["someone-else@example.com", existing.email])
               )

      assert id == existing.id
      refute Accounts.get_user_by_email("someone-else@example.com")
    end

    test "ignores an unverified primary email" do
      existing = user_fixture()

      assert {:error, :no_verified_email} =
               Accounts.resolve_identity_login(
                 "github",
                 github_attrs(email: existing.email, email_verified: false)
               )

      assert Accounts.list_user_identities(Scope.for_user(existing)) == []
    end
  end

  describe "link_identity_by_token/1" do
    setup do
      %{user: unconfirmed_user_fixture()}
    end

    defp link_token(user, identity) do
      extract_user_token(fn url ->
        Accounts.deliver_link_identity_instructions(user, identity, url)
      end)
    end

    test "links the identity, confirms the user and uses up the token", %{user: user} do
      token = link_token(user, %{provider: "github", provider_uid: "77", login: "octo"})

      assert {user, %{provider: "github", provider_uid: "77", login: "octo"}} =
               Accounts.get_link_identity_token(token)

      assert {:ok, linked} = Accounts.link_identity_by_token(token)
      assert linked.id == user.id
      assert linked.confirmed_at

      assert [%UserIdentity{provider_uid: "77", login: "octo"}] =
               Accounts.list_user_identities(Scope.for_user(user))

      assert {:error, :invalid_token} = Accounts.link_identity_by_token(token)
    end

    test "refuses an identity already linked to another user", %{user: user} do
      {:ok, _other} =
        Accounts.resolve_identity_login("github", %{
          provider_uid: "77",
          email: unique_user_email(),
          email_verified: true
        })

      token = link_token(user, %{provider: "github", provider_uid: "77", login: "octo"})
      assert {:error, :already_linked} = Accounts.link_identity_by_token(token)
      assert Accounts.list_user_identities(Scope.for_user(user)) == []
    end

    test "rejects expired and unknown tokens", %{user: user} do
      token = link_token(user, %{provider: "github", provider_uid: "77", login: "octo"})
      {1, nil} = Repo.update_all(UserToken, set: [inserted_at: ~U[2020-01-01 00:00:00Z]])

      assert {:error, :invalid_token} = Accounts.link_identity_by_token(token)
      assert {:error, :invalid_token} = Accounts.link_identity_by_token("nope")
    end
  end
end
