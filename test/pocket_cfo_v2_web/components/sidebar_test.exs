defmodule PocketCfoV2Web.SidebarTest do
  use ExUnit.Case, async: true

  import Phoenix.Component
  import Phoenix.LiveViewTest
  import PocketCfoV2Web.CoreComponents

  alias Phoenix.LiveView.JS

  defp find(html, selector), do: html |> LazyHTML.from_fragment() |> LazyHTML.query(selector)
  defp present?(html, selector), do: Enum.count(find(html, selector)) == 1

  defp attribute(html, selector, name),
    do: find(html, selector) |> LazyHTML.attribute(name) |> hd()

  setup do
    assigns = %{}

    html =
      rendered_to_string(~H"""
      <.sidebar id="details" title="Details">
        <p id="body">Content</p>
      </.sidebar>
      """)

    %{html: html}
  end

  test "it starts closed, as a modal dialog with its title and content", %{html: html} do
    assert present?(html, "#details.hidden")

    assert present?(
             html,
             ~s|#details-panel[role=dialog][aria-modal=true][aria-labelledby="details-title"]|
           )

    assert find(html, "#details-title") |> LazyHTML.text() =~ "Details"
    assert present?(html, "#details-panel #body")
  end

  test "focus stays inside while it is open", %{html: html} do
    assert attribute(html, "#details-panel", "phx-hook") == "Phoenix.FocusWrap"
  end

  test "the close button, the backdrop and Escape close it", %{html: html} do
    closing = Phoenix.json_library().encode!(hide_sidebar("details").ops)

    assert attribute(html, "#details-close", "phx-click") == closing
    assert attribute(html, "#details-backdrop", "phx-click") == closing
    assert attribute(html, "#details-panel", "phx-keydown") == closing
    assert attribute(html, "#details-panel", "phx-key") == "Escape"
  end

  test "opening moves focus in and closing gives it back" do
    open = show_sidebar("details").ops |> Enum.map(&hd/1)
    close = hide_sidebar("details").ops |> Enum.map(&hd/1)

    assert List.first(open) == "push_focus"
    assert List.last(open) == "focus_first"
    assert List.last(close) == "pop_focus"
    assert %JS{} = show_sidebar(%JS{}, "details")
  end
end
