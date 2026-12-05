defmodule PocketCfoV2.Clients.Countries do
  @moduledoc """
  Countries a client can be in, by ISO 3166-1 alpha-2 code with an English name.
  A fixed list until REF-2 keeps countries (names per language, EU membership) as data.
  """

  @countries [
    {"AT", "Austria"},
    {"AU", "Australia"},
    {"BE", "Belgium"},
    {"BG", "Bulgaria"},
    {"CA", "Canada"},
    {"CH", "Switzerland"},
    {"CY", "Cyprus"},
    {"CZ", "Czechia"},
    {"DE", "Germany"},
    {"DK", "Denmark"},
    {"EE", "Estonia"},
    {"ES", "Spain"},
    {"FI", "Finland"},
    {"FR", "France"},
    {"GB", "United Kingdom"},
    {"GR", "Greece"},
    {"HR", "Croatia"},
    {"HU", "Hungary"},
    {"IE", "Ireland"},
    {"IL", "Israel"},
    {"IN", "India"},
    {"IS", "Iceland"},
    {"IT", "Italy"},
    {"JP", "Japan"},
    {"LI", "Liechtenstein"},
    {"LT", "Lithuania"},
    {"LU", "Luxembourg"},
    {"LV", "Latvia"},
    {"MK", "North Macedonia"},
    {"MT", "Malta"},
    {"NL", "Netherlands"},
    {"NO", "Norway"},
    {"NZ", "New Zealand"},
    {"PL", "Poland"},
    {"PT", "Portugal"},
    {"RO", "Romania"},
    {"RS", "Serbia"},
    {"SE", "Sweden"},
    {"SG", "Singapore"},
    {"SI", "Slovenia"},
    {"SK", "Slovakia"},
    {"TR", "Türkiye"},
    {"UA", "Ukraine"},
    {"AE", "United Arab Emirates"},
    {"US", "United States"}
  ]

  def all, do: Enum.sort_by(@countries, &elem(&1, 1))
  def codes, do: Enum.map(@countries, &elem(&1, 0))

  def name(code) do
    case List.keyfind(@countries, code, 0) do
      {_, name} -> name
      nil -> code
    end
  end
end
