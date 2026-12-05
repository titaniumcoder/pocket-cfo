defmodule PocketCfoV2Web.CardTest do
  use ExUnit.Case, async: true

  import Phoenix.Component
  import Phoenix.LiveViewTest
  import PocketCfoV2Web.CoreComponents

  defp find(html, selector), do: html |> LazyHTML.from_fragment() |> LazyHTML.query(selector)
  defp present?(html, selector), do: Enum.count(find(html, selector)) == 1

  test "a plain card has its title, subtitle and content" do
    assigns = %{}

    html =
      rendered_to_string(~H"""
      <.card id="contact" title="Contact">
        <:subtitle>How to reach them</:subtitle>
        <p id="body">Content</p>
      </.card>
      """)

    assert present?(html, "section#contact h2")
    assert find(html, "section#contact h2") |> LazyHTML.text() =~ "Contact"
    assert find(html, "section#contact p") |> LazyHTML.text() =~ "How to reach them"
    assert present?(html, "section#contact #body")
    refute present?(html, "details")
  end

  test "a card without content shows only its title" do
    assigns = %{}
    html = rendered_to_string(~H|<.card id="invoices" title="Invoices" />|)

    assert present?(html, "section#invoices h2")
    refute present?(html, "section#invoices > div + div")
  end

  test "the title's heading level is 2 by default and can be set" do
    assigns = %{}

    html =
      rendered_to_string(~H"""
      <.card id="section" title="Section">Content</.card>
      <.card id="inner" title="Inner" level={3}>Content</.card>
      <.card id="page" title="Sign in" level={1}>Content</.card>
      """)

    assert present?(html, "section#section h2")
    assert present?(html, "section#inner h3")
    assert present?(html, "section#page .text-center > h1")
    refute present?(html, "section#page h2")
  end

  test "a collapsible card starts open by default and keeps the owner's choice" do
    assigns = %{}

    html =
      rendered_to_string(~H"""
      <.card id="address" title="Address" collapsible>
        <p id="body">Content</p>
      </.card>
      """)

    assert present?(html, "details#address[open]")
    assert present?(html, "details#address > summary h2")
    assert present?(html, "details#address #body")

    assert find(html, "details#address") |> LazyHTML.attribute("phx-mounted") |> hd() =~
             "ignore_attrs"
  end

  test "a collapsible card can start closed" do
    assigns = %{}

    html =
      rendered_to_string(~H"""
      <.card id="tax-ids" title="Tax IDs" collapsible open={false}>Content</.card>
      """)

    assert present?(html, "details#tax-ids")
    refute present?(html, "details#tax-ids[open]")
  end
end
