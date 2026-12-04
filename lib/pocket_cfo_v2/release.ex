defmodule PocketCfoV2.Release do
  @moduledoc """
  Tasks run inside a release, where Mix is not available:

      bin/pocket_cfo_v2 eval "PocketCfoV2.Release.smoke()"
      bin/pocket_cfo_v2 eval 'PocketCfoV2.Release.smoke("you@example.com")'
      bin/pocket_cfo_v2 eval 'PocketCfoV2.Release.make_admin("you@example.com")'
  """

  @app :pocket_cfo_v2

  @doc "Runs the LLM check and, given an address, the SES mail check."
  def smoke(mail_to \\ nil) do
    {:ok, _} = Application.ensure_all_started(:req)
    Application.load(@app)

    results = [
      PocketCfoV2.Smoke.llm() | if(mail_to, do: [PocketCfoV2.Smoke.mail(mail_to)], else: [])
    ]

    Enum.each(results, fn {status, msg} -> IO.puts("#{status}: #{msg}") end)
    results
  end

  @doc "Gives an existing user the admin flag (LiveDashboard access)."
  def make_admin(email) when is_binary(email) do
    {:ok, _} = Application.ensure_all_started(@app)

    case PocketCfoV2.Accounts.get_user_by_email(email) do
      nil ->
        IO.puts("no user with email #{email}")
        {:error, :not_found}

      user ->
        {:ok, _} = PocketCfoV2.Accounts.set_admin(user, true)
        IO.puts("#{email} is now an admin")
        :ok
    end
  end
end
