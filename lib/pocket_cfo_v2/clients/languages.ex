defmodule PocketCfoV2.Clients.Languages do
  @moduledoc """
  The invoice languages (v1 §8 "Languages"). A fixed list until REF-1 keeps them as
  reviewed data.
  """

  @languages [
    {"de", "German"},
    {"en", "English"},
    {"fr", "French"},
    {"bg", "Bulgarian"},
    {"ro", "Romanian"},
    {"pl", "Polish"}
  ]

  def all, do: @languages
  def codes, do: Enum.map(@languages, &elem(&1, 0))

  def name(code) do
    case List.keyfind(@languages, code, 0) do
      {_, name} -> name
      nil -> code
    end
  end
end
