defmodule PocketCfoV2.Accounts do
  @moduledoc """
  The Accounts context.
  """

  import Ecto.Query, warn: false
  alias PocketCfoV2.Repo

  alias PocketCfoV2.Accounts.{User, UserIdentity, UserToken, UserNotifier}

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
  Finds or creates the user behind an external login and refreshes its profile.

  `attrs` carries what the provider reported:

    * `:provider_uid` (required) - the provider's stable user id
    * `:login` - the handle, e.g. the GitHub username
    * `:email` - the primary email, used only when `:email_verified` is true
    * `:email_verified` - whether the provider verified that email
    * `:verified_emails` - all addresses the provider verified (optional)
    * `:name`, `:avatar_url` - profile fields

  Lookup order:

    1. an identity with this provider and uid: that user;
    2. otherwise a user whose email is one of the verified addresses
       (primary first): the identity is linked to it, so magic-link and
       GitHub logins share one account;
    3. otherwise a new, already confirmed user with the verified primary email.

  Returns `{:ok, user}`, or `{:error, :no_verified_email}` when a new
  account would be needed but the provider gave no verified email.
  """
  def upsert_user_from_identity(provider, attrs) when is_binary(provider) do
    attrs = Map.new(attrs)
    uid = to_string(Map.fetch!(attrs, :provider_uid))
    identity_attrs = %{provider: provider, provider_uid: uid, login: attrs[:login]}
    profile = Map.take(attrs, [:name, :avatar_url])
    email = if attrs[:email_verified], do: attrs[:email]
    candidates = Enum.uniq(Enum.reject([email | attrs[:verified_emails] || []], &is_nil/1))

    Repo.transact(fn ->
      identity =
        UserIdentity
        |> Repo.get_by(provider: provider, provider_uid: uid)
        |> Repo.preload(:user)

      with {:ok, user} <- find_or_create_identity_user(identity, email, candidates),
           {:ok, _identity} <- put_identity(identity, user, identity_attrs),
           {:ok, user} <- user |> User.profile_changeset(profile) |> Repo.update() do
        {:ok, user}
      end
    end)
  end

  @doc """
  Lists the external identities linked to a user.
  """
  def list_user_identities(%User{id: user_id}) do
    Repo.all(from i in UserIdentity, where: i.user_id == ^user_id, order_by: i.provider)
  end

  defp find_or_create_identity_user(%UserIdentity{user: user}, _email, _candidates),
    do: {:ok, user}

  defp find_or_create_identity_user(nil, email, candidates) do
    case Enum.find_value(candidates, &get_user_by_email/1) do
      %User{confirmed_at: nil} = user -> user |> User.confirm_changeset() |> Repo.update()
      %User{} = user -> {:ok, user}
      nil when is_binary(email) -> create_confirmed_user(email)
      nil -> {:error, :no_verified_email}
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
