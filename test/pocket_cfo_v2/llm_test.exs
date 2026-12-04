defmodule PocketCfoV2.LLMTest do
  use ExUnit.Case, async: true

  alias PocketCfoV2.LLM

  test "posts the prompt and returns the first choice" do
    Req.Test.stub(LLM, fn conn ->
      assert conn.request_path == "/v1/chat/completions"
      assert Plug.Conn.get_req_header(conn, "authorization") == ["Bearer test-key"]

      {:ok, body, conn} = Plug.Conn.read_body(conn)
      assert %{"model" => "test-model", "messages" => [%{"content" => "hi"}]} = JSON.decode!(body)

      Req.Test.json(conn, %{
        "model" => "test-model",
        "choices" => [%{"message" => %{"role" => "assistant", "content" => "hello"}}]
      })
    end)

    assert {:ok, %{model: "test-model", text: "hello"}} = LLM.complete("hi")
  end

  test "returns the status on an HTTP error" do
    Req.Test.stub(LLM, fn conn ->
      conn |> Plug.Conn.put_status(401) |> Req.Test.json(%{"error" => "bad key"})
    end)

    assert {:error, {:http_status, 401, _}} = LLM.complete("hi")
  end

  test "reports missing configuration" do
    assert {:error, {:missing_config, :api_key}} = LLM.complete("hi", api_key: nil)
  end
end
