defmodule PocketCfoV2.Smoke do
  @moduledoc """
  Checks that the outside services answer: the LLM router (Requesty) and
  Amazon SES. Used by `mix pocket.smoke` in dev and, in a release, by
  `bin/pocket_cfo_v2 eval "PocketCfoV2.Release.smoke()"`.

  Each check returns `{:ok, message}` or `{:error, message}`.
  """
  import Swoosh.Email

  @doc "Asks the LLM for a one-line answer."
  def llm do
    case PocketCfoV2.LLM.complete("Reply with exactly: pocket-cfo smoke ok") do
      {:ok, %{model: model, text: text}} -> {:ok, "LLM #{model}: #{String.trim(text)}"}
      {:error, reason} -> {:error, "LLM failed: #{inspect(reason)}"}
    end
  end

  @doc """
  Sends one test mail to `to` through Amazon SES, whatever the configured
  application mailer is (so it works from dev too).
  """
  def mail(to) when is_binary(to) do
    ses = Application.get_env(:pocket_cfo_v2, :ses, [])
    from = Application.get_env(:pocket_cfo_v2, :mail_from, "noreply@example.com")

    email =
      new()
      |> to(to)
      |> from({"Pocket CFO", from})
      |> subject("Pocket CFO smoke test")
      |> text_body("If you can read this, Amazon SES delivers mail for Pocket CFO v2.")

    config = Keyword.put(ses, :adapter, Swoosh.Adapters.AmazonSES)

    case Swoosh.Mailer.deliver(email, config) do
      {:ok, meta} -> {:ok, "SES sent to #{to} from #{from} (#{inspect(meta)})"}
      {:error, reason} -> {:error, "SES failed: #{inspect(reason)}"}
    end
  end
end
