# Seeds the owner account (an admin), so magic-link login works before any GitHub login
# (registration is switched off). Run with `mix run priv/repo/seeds.exs`;
# `mix ecto.setup` runs it too. Safe to run repeatedly.
alias PocketCfoV2.Accounts
alias PocketCfoV2.Accounts.User
alias PocketCfoV2.Repo

case System.get_env("OWNER_EMAIL") do
  email when email in [nil, ""] ->
    IO.puts("seeds: OWNER_EMAIL not set, no owner seeded")

  email ->
    case Accounts.get_user_by_email(email) do
      %User{} = user ->
        {:ok, _} = Accounts.set_admin(user, true)
        IO.puts("seeds: owner #{email} already exists, admin ensured")

      nil ->
        user =
          %User{}
          |> User.email_changeset(%{email: email})
          |> User.confirm_changeset()
          |> Repo.insert!()

        {:ok, _} = Accounts.set_admin(user, true)
        IO.puts("seeds: owner #{email} created as admin")
    end
end
