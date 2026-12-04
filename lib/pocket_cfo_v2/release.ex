defmodule PocketCfoV2.Release do
  @moduledoc """
  Tasks run inside a release, where Mix is not available:

      bin/pocket_cfo_v2 eval "PocketCfoV2.Release.smoke()"
      bin/pocket_cfo_v2 eval 'PocketCfoV2.Release.smoke("you@example.com")'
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
end
