defmodule PocketCfoV2Web.FlashTest do
  use ExUnit.Case, async: true

  import Phoenix.LiveViewTest

  alias PocketCfoV2Web.CoreComponents
  alias PocketCfoV2Web.Layouts

  defp toast(html, selector), do: html |> LazyHTML.from_fragment() |> LazyHTML.query(selector)

  test "an info toast closes itself and shows its countdown bar" do
    html = render_component(&CoreComponents.flash/1, kind: :info, flash: %{"info" => "Saved."})

    assert toast(html, "#flash-info[data-autodismiss][phx-hook]") |> Enum.count() == 1
    assert toast(html, "#flash-info [data-toast-bar]") |> Enum.count() == 1
    assert toast(html, "#flash-info [data-toast-close][phx-click]") |> Enum.count() == 1
  end

  test "an error toast stays until it is closed" do
    html = render_component(&CoreComponents.flash/1, kind: :error, flash: %{"error" => "Failed."})

    assert toast(html, "#flash-error") |> Enum.count() == 1
    assert toast(html, "#flash-error[data-autodismiss]") |> Enum.empty?()
    assert toast(html, "#flash-error [data-toast-bar]") |> Enum.empty?()
  end

  test "toasts stack in one column below the header" do
    html =
      render_component(&Layouts.flash_group/1, flash: %{"info" => "Saved.", "error" => "Failed."})

    assert toast(html, "#flash-group.flex-col > #flash-info") |> Enum.count() == 1
    assert toast(html, "#flash-group.flex-col > #flash-error") |> Enum.count() == 1
  end
end
