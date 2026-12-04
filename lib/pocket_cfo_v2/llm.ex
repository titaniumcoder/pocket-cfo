defmodule PocketCfoV2.LLM do
  @moduledoc """
  Minimal client for an OpenAI-compatible chat completions API (Requesty in
  production: `OPENAI_BASE_URL`, `OPENAI_API_KEY`, `OPENAI_MODEL`).

  Configured under `config :pocket_cfo_v2, PocketCfoV2.LLM` with `:base_url`,
  `:api_key`, `:model` and optional `:req_options` (used by tests to plug in
  `Req.Test`).
  """

  @doc """
  Sends a single user prompt and returns `{:ok, %{model: model, text: text}}`.
  """
  def complete(prompt, opts \\ []) when is_binary(prompt) do
    config = Keyword.merge(Application.get_env(:pocket_cfo_v2, __MODULE__, []), opts)

    with {:ok, api_key} <- fetch(config, :api_key),
         {:ok, model} <- fetch(config, :model),
         {:ok, base_url} <- fetch(config, :base_url) do
      [
        method: :post,
        url: String.trim_trailing(base_url, "/") <> "/chat/completions",
        auth: {:bearer, api_key},
        json: %{model: model, messages: [%{role: "user", content: prompt}]},
        retry: false
      ]
      |> Keyword.merge(Keyword.get(config, :req_options, []))
      |> Req.request()
      |> handle_response()
    end
  end

  defp handle_response({:ok, %Req.Response{status: 200, body: body}}) do
    case body do
      %{"choices" => [%{"message" => %{"content" => text}} | _]} ->
        {:ok, %{model: body["model"], text: text}}

      other ->
        {:error, {:unexpected_body, other}}
    end
  end

  defp handle_response({:ok, %Req.Response{status: status, body: body}}),
    do: {:error, {:http_status, status, body}}

  defp handle_response({:error, exception}), do: {:error, exception}

  defp fetch(config, key) do
    case config[key] do
      value when is_binary(value) and value != "" -> {:ok, value}
      _ -> {:error, {:missing_config, key}}
    end
  end
end
