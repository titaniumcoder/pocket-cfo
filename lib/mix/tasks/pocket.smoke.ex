defmodule Mix.Tasks.Pocket.Smoke do
  @shortdoc "Checks that Requesty (LLM) and Amazon SES answer"
  @moduledoc """
  Checks the outside services with the credentials from the environment
  (`.env`, loaded by mise).

      mix pocket.smoke                          # LLM only
      mix pocket.smoke --llm
      mix pocket.smoke --mail you@example.com   # one real mail through SES
      mix pocket.smoke --llm --mail you@example.com

  Exits non-zero if any check fails.
  """
  use Mix.Task

  @requirements ["app.config"]

  @impl true
  def run(args) do
    {opts, _, _} = OptionParser.parse(args, strict: [llm: :boolean, mail: :string])
    {:ok, _} = Application.ensure_all_started([:req, :swoosh])

    llm? = opts[:llm] || !opts[:mail]

    results =
      if(llm?, do: [PocketCfoV2.Smoke.llm()], else: []) ++
        if(to = opts[:mail], do: [PocketCfoV2.Smoke.mail(to)], else: [])

    Enum.each(results, fn
      {:ok, msg} -> Mix.shell().info("ok    " <> msg)
      {:error, msg} -> Mix.shell().error("FAIL  " <> msg)
    end)

    if Enum.any?(results, &match?({:error, _}, &1)), do: exit({:shutdown, 1})
  end
end
