defmodule PocketCfoV2Web.InputTest do
  use ExUnit.Case, async: true

  import Phoenix.Component
  import Phoenix.LiveViewTest
  import PocketCfoV2Web.CoreComponents

  defp label(html),
    do: html |> LazyHTML.from_fragment() |> LazyHTML.query("label") |> LazyHTML.text()

  test "a required input ends its label with a star" do
    assigns = %{}
    html = rendered_to_string(~H|<.input name="city" value="" label="City" required />|)
    assert label(html) =~ ~r/City\x{00A0}\*/u
  end

  test "an optional input has no star" do
    assigns = %{}
    html = rendered_to_string(~H|<.input name="street" value="" label="Street" />|)
    refute label(html) =~ "*"
  end
end
