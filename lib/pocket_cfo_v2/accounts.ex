defmodule PocketCfoV2.Accounts do
  @moduledoc """
  The Accounts context.
  """

  import Ecto.Query, warn: false
  alias PocketCfoV2.Repo

  alias PocketCfoV2.Accounts.{Scope, User, UserIdentity, UserNotifier, UserToken}

  ## Database getters

  @doc """
  Gets a user by email.

  ## Examples

      iex> get_user_by_email("foo@example.com")
      %User{}

      iex> get_user_by_email("unknown@example.com")
      nil

  """
  def get_user_by_email(email) when is_binary(email) do
    Repo.get_by(User, email: email)
  end

  @doc """
  Gets a single user.

  Raises `Ecto.NoResultsError` if the User does not exist.

  ## Examples

      iex> get_user!(123)
      %User{}

      iex> get_user!(456)
      ** (Ecto.NoResultsError)

  """
  def get_user!(id), do: Repo.get!(User, id)

  @doc """
  Gets a single user, or `nil`.
  """
  def get_user(id), do: Repo.get(User, id)

  ## User registration

  @doc """
  Registers a user.

  ## Examples

      iex> register_user(%{field: value})
      {:ok, %User{}}

      iex> register_user(%{field: bad_value})
      {:error, %Ecto.Changeset{}}

  """
  def register_user(attrs) do
    %User{}
    |> User.email_changeset(attrs)
    |> Repo.insert()
  end

  ## Settings

  @doc """
  Checks whether the user is in sudo mode.

  The user is in sudo mode when the last authentication was done no further
  than 20 minutes ago. The limit can be given as second argument in minutes.
  """
  def sudo_mode?(user, minutes \\ -20)

  def sudo_mode?(%User{authenticated_at: ts}, minutes) when is_struct(ts, DateTime) do
    DateTime.after?(ts, DateTime.utc_now() |> DateTime.add(minutes, :minute))
  end

  def sudo_mode?(_user, _minutes), do: false

  @doc """
  Returns an `%Ecto.Changeset{}` for changing the user email.

  See `PocketCfoV2.Accounts.User.email_changeset/3` for a list of supported options.

  ## Examples

      iex> change_user_email(user)
      %Ecto.Changeset{data: %User{}}

  """
  def change_user_email(user, attrs \\ %{}, opts \\ []) do
    User.email_changeset(user, attrs, opts)
  end

  @doc """
  Updates the user email using the given token.

  If the token matches, the user email is updated and the token is deleted.
  """
  def update_user_email(user, token) do
    context = "change:#{user.email}"

    Repo.transact(fn ->
      with {:ok, query} <- UserToken.verify_change_email_token_query(token, context),
           %UserToken{sent_to: email} <- Repo.one(query),
           {:ok, user} <- Repo.update(User.email_changeset(user, %{email: email})),
           {_count, _result} <-
             Repo.delete_all(from(UserToken, where: [user_id: ^user.id, context: ^context])) do
        {:ok, user}
      else
        _ -> {:error, :transaction_aborted}
      end
    end)
  end

  ## External identities (OAuth)

  @doc """
  Resolves an external login (e.g. GitHub) to a user, without ever linking
  it to an existing account on its own.

  `attrs` carries what the provider reported:

    * `:provider_uid` (required) - the provider's stable user id
    * `:login` - the handle, e.g. the GitHub username
    * `:email` - the primary email, used only when `:email_verified` is true
    * `:email_verified` - whether the provider verified that email
    * `:verified_emails` - all addresses the provider verified (optional)
    * `:name`, `:avatar_url` - profile fields

  Returns:

    * `{:ok, user}` - the identity is already linked (its profile is
      refreshed), or no account uses any of the verified addresses and a new,
      confirmed user was created with the verified primary email;
    * `{:link_required, user}` - an existing account uses one of the verified
      addresses. Nothing is changed; the link has to be confirmed through
      `deliver_link_identity_instructions/3` and `link_identity_by_token/1`;
    * `{:error, :no_verified_email}` - no account, and no verified primary
      email to create one with.
  """
  def resolve_identity_login(provider, attrs) when is_binary(provider) do
    attrs = Map.new(attrs)
    uid = to_string(Map.fetch!(attrs, :provider_uid))
    identity_attrs = %{provider: provider, provider_uid: uid, login: attrs[:login]}
    profile = Map.take(attrs, [:name, :avatar_url])
    email = if attrs[:email_verified], do: attrs[:email]
    candidates = Enum.uniq(Enum.reject([email | attrs[:verified_emails] || []], &is_nil/1))

    identity =
      UserIdentity
      |> Repo.get_by(provider: provider, provider_uid: uid)
      |> Repo.preload(:user)

    cond do
      identity ->
        Repo.transact(fn -> log_in_existing_identity(identity, identity_attrs, profile) end)

      user = Enum.find_value(candidates, &get_user_by_email/1) ->
        {:link_required, user}

      email ->
        Repo.transact(fn -> register_from_identity(email, identity_attrs, profile) end)

      true ->
        {:error, :no_verified_email}
    end
  end

  defp log_in_existing_identity(identity, identity_attrs, profile) do
    with {:ok, _identity} <- put_identity(identity, identity.user, identity_attrs) do
      identity.user |> User.profile_changeset(profile) |> Repo.update()
    end
  end

  defp register_from_identity(email, identity_attrs, profile) do
    with {:ok, user} <- create_confirmed_user(email),
         {:ok, _identity} <- put_identity(nil, user, identity_attrs) do
      user |> User.profile_changeset(profile) |> Repo.update()
    end
  end

  @doc """
  Mails `user` a link that confirms linking the external login described by
  `identity` (`%{provider: ..., provider_uid: ..., login: ...}`) to the account.
  """
  def deliver_link_identity_instructions(%User{} = user, identity, url_fun)
      when is_function(url_fun, 1) do
    %{provider: provider, provider_uid: uid} = identity
    login = identity[:login] || ""
    context = "link:#{provider}:#{uid}:#{login}"

    {encoded_token, user_token} = UserToken.build_email_token(user, context)
    Repo.insert!(user_token)

    UserNotifier.deliver_link_identity_instructions(
      user,
      provider,
      login,
      url_fun.(encoded_token)
    )
  end

  @doc """
  Returns `{user, %{provider: ..., provider_uid: ..., login: ...}}` for a
  valid link token, or `nil`.
  """
  def get_link_identity_token(token) do
    with {:ok, query} <- UserToken.verify_link_identity_token_query(token),
         {user, user_token} <- Repo.one(query) do
      {user, parse_link_context(user_token.context)}
    else
      _ -> nil
    end
  end

  @doc """
  Declines a link: deletes a valid link token. Returns what it would have
  linked, `{user, identity}`, or `nil` for an invalid token.
  """
  def decline_link_identity_token(token) do
    with {:ok, query} <- UserToken.verify_link_identity_token_query(token),
         {user, user_token} <- Repo.one(query) do
      Repo.delete!(user_token)
      {user, parse_link_context(user_token.context)}
    else
      _ -> nil
    end
  end

  @doc """
  Links the external login carried by a link token to its user, confirms the
  user if needed and uses up the token.

  Returns `{:ok, user}` or `{:error, :invalid_token | :already_linked}`.
  """
  def link_identity_by_token(token) do
    with {:ok, query} <- UserToken.verify_link_identity_token_query(token),
         {user, user_token} <- Repo.one(query) do
      identity = parse_link_context(user_token.context)

      Repo.transact(fn ->
        Repo.delete!(user_token)
        link_confirmed_identity(user, identity)
      end)
    else
      _ -> {:error, :invalid_token}
    end
  end

  defp link_confirmed_identity(user, identity) do
    case Repo.get_by(UserIdentity,
           provider: identity.provider,
           provider_uid: identity.provider_uid
         ) do
      %UserIdentity{user_id: user_id} when user_id == user.id ->
        {:ok, user}

      %UserIdentity{} ->
        {:error, :already_linked}

      nil ->
        with {:ok, _identity} <- put_identity(nil, user, identity) do
          confirm_unless_confirmed(user)
        end
    end
  end

  defp confirm_unless_confirmed(%User{confirmed_at: nil} = user),
    do: user |> User.confirm_changeset() |> Repo.update()

  defp confirm_unless_confirmed(user), do: {:ok, user}

  defp parse_link_context(context) do
    ["link", provider, uid, login] = String.split(context, ":", parts: 4)
    %{provider: provider, provider_uid: uid, login: if(login == "", do: nil, else: login)}
  end

  @doc """
  Lists the external identities linked to the scope's user.
  """
  def list_user_identities(%Scope{user: %User{id: user_id}}) do
    Repo.all(from i in UserIdentity, where: i.user_id == ^user_id, order_by: i.provider)
  end

  @doc """
  Grants or revokes the admin flag (operator tools like LiveDashboard).
  Only for seeds and release tasks; there is no form for it.
  """
  def set_admin(%User{} = user, admin?) when is_boolean(admin?) do
    user |> Ecto.Changeset.change(admin: admin?) |> Repo.update()
  end

  @doc """
  Removes one of the scope's user's external identities. The email link keeps working,
  so the user can never lock themselves out this way.

  Returns `{:ok, identity}` or `{:error, :not_found}` (also for another
  user's identity, an unknown id or one that is not a UUID).
  """
  def delete_user_identity(%Scope{user: %User{id: user_id}}, identity_id) do
    with {:ok, id} <- Ecto.UUID.cast(identity_id),
         %UserIdentity{} = identity <- Repo.get_by(UserIdentity, id: id, user_id: user_id) do
      Repo.delete(identity)
    else
      _ -> {:error, :not_found}
    end
  end

  defp create_confirmed_user(email) do
    %User{}
    |> User.email_changeset(%{email: email})
    |> User.confirm_changeset()
    |> Repo.insert()
  end

  defp put_identity(nil, user, attrs) do
    %UserIdentity{user_id: user.id} |> UserIdentity.changeset(attrs) |> Repo.insert()
  end

  defp put_identity(%UserIdentity{} = identity, _user, attrs) do
    identity |> UserIdentity.changeset(attrs) |> Repo.update()
  end

  ## Session

  @doc """
  Generates a session token.
  """
  def generate_user_session_token(user) do
    {token, user_token} = UserToken.build_session_token(user)
    Repo.insert!(user_token)
    token
  end

  @doc """
  Gets the user with the given signed token.

  If the token is valid `{user, token_inserted_at}` is returned, otherwise `nil` is returned.
  """
  def get_user_by_session_token(token) do
    {:ok, query} = UserToken.verify_session_token_query(token)
    Repo.one(query)
  end

  @doc """
  Gets the user with the given magic link token.
  """
  def get_user_by_magic_link_token(token) do
    with {:ok, query} <- UserToken.verify_magic_link_token_query(token),
         {user, _token} <- Repo.one(query) do
      user
    else
      _ -> nil
    end
  end

  @doc """
  Logs the user in by magic link.

  There are three cases to consider:

  1. The user has already confirmed their email. They are logged in
     and the magic link is expired.

  2. The user has not confirmed their email. The user gets confirmed,
     logged in, and all tokens - including session ones - are expired.
     In theory, no other tokens exist but we delete all of them for best
     security practices. (There are no passwords in this app, so the
     generator's "unconfirmed user with a password" case cannot occur.)
  """
  def login_user_by_magic_link(token) do
    {:ok, query} = UserToken.verify_magic_link_token_query(token)

    case Repo.one(query) do
      {%User{confirmed_at: nil} = user, _token} ->
        user
        |> User.confirm_changeset()
        |> update_user_and_delete_all_tokens()

      {user, token} ->
        Repo.delete!(token)
        {:ok, {user, []}}

      nil ->
        {:error, :not_found}
    end
  end

  @doc ~S"""
  Delivers the update email instructions to the given user.

  ## Examples

      iex> deliver_user_update_email_instructions(user, current_email, &url(~p"/users/settings/confirm-email/#{&1}"))
      {:ok, %{to: ..., body: ...}}

  """
  def deliver_user_update_email_instructions(%User{} = user, current_email, update_email_url_fun)
      when is_function(update_email_url_fun, 1) do
    {encoded_token, user_token} = UserToken.build_email_token(user, "change:#{current_email}")

    Repo.insert!(user_token)
    UserNotifier.deliver_update_email_instructions(user, update_email_url_fun.(encoded_token))
  end

  @doc """
  Delivers the magic link login instructions to the given user.
  """
  def deliver_login_instructions(%User{} = user, magic_link_url_fun)
      when is_function(magic_link_url_fun, 1) do
    {encoded_token, user_token} = UserToken.build_email_token(user, "login")
    Repo.insert!(user_token)
    UserNotifier.deliver_login_instructions(user, magic_link_url_fun.(encoded_token))
  end

  @doc """
  Deletes the signed token with the given context.
  """
  def delete_user_session_token(token) do
    Repo.delete_all(from(UserToken, where: [token: ^token, context: "session"]))
    :ok
  end

  ## Token helper

  defp update_user_and_delete_all_tokens(changeset) do
    Repo.transact(fn ->
      with {:ok, user} <- Repo.update(changeset) do
        tokens_to_expire = Repo.all_by(UserToken, user_id: user.id)

        Repo.delete_all(from(t in UserToken, where: t.id in ^Enum.map(tokens_to_expire, & &1.id)))

        {:ok, {user, tokens_to_expire}}
      end
    end)
  end
end
