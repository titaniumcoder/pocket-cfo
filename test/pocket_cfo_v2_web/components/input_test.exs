defmodule PocketCfoV2Web.InputTest do
  use ExUnit.Case, async: true

  import Phoenix.Component
  import Phoenix.LiveViewTest
  import PocketCfoV2Web.CoreComponents

  defp stars(html),
    do: html |> LazyHTML.from_fragment() |> LazyHTML.query("label span[aria-hidden]")

  test "a required text input marks its label with a star" do
    assigns = %{}

    html =
      rendered_to_string(~H"""
      <.input name="city" value="" label="City" required />
      """)

    assert LazyHTML.text(stars(html)) == "*"
  end

  test "a required select marks its label with a star" do
    assigns = %{}

    html =
      rendered_to_string(~H"""
      <.input name="country" type="select" value="" label="Country" options={[]} required />
      """)

    assert LazyHTML.text(stars(html)) == "*"
  end

  test "an optional input has no star" do
    assigns = %{}

    html =
      rendered_to_string(~H"""
      <.input name="street" value="" label="Street and number" />
      """)

    assert Enum.empty?(stars(html))
  end
end
