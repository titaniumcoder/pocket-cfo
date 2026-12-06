defmodule PocketCfoV2.Clients.Countries do
  @moduledoc """
  Every country a client can be in, by ISO 3166-1 alpha-2 code, with names from
  Unicode CLDR in each invoice language. REF-2 adds EU membership and VAT prefixes.

  Each country also has an invoice language the form preselects: its most-spoken
  official language among `PocketCfoV2.Clients.Languages`, else English.
  """

  alias PocketCfoV2.Cldr.Territory
  alias PocketCfoV2.Clients.Languages

  @fallback_language "en"
  @official ["official", "de_facto_official"]

  @codes Territory.country_codes(as: :binary)

  @default_languages Map.new(@codes, fn code ->
                       {:ok, info} = Territory.info(code)

                       language =
                         info.language_population
                         |> Enum.filter(fn {_, data} -> data[:official_status] in @official end)
                         |> Enum.sort_by(fn {_, data} -> data[:population_percent] end, :desc)
                         |> Enum.map(fn {lang, _} -> lang end)
                         |> Enum.find(@fallback_language, &(&1 in Languages.codes()))

                       {code, language}
                     end)

  @doc "All ISO codes."
  def codes, do: @codes

  @doc "`{code, name}` for every country, sorted by name in `locale` (an invoice language)."
  def all(locale \\ "en") do
    @codes
    |> Enum.map(&{&1, name(&1, locale)})
    |> Enum.sort_by(fn {_, name} -> sort_key(name) end)
  end

  @doc "The country's name in `locale`, the code itself when unknown, `nil` without a code."
  def name(code, locale \\ "en")
  def name(nil, _locale), do: nil

  def name(code, locale) do
    case Territory.from_territory_code(code, locale: locale) do
      {:ok, name} -> name
      {:error, _} -> code
    end
  end

  @doc """
  The country's flag as an emoji, built from its two letters (`"CH"` → 🇨🇭). Systems
  without flag emoji show the two letters instead.
  """
  def flag(<<a, b>>) when a in ?A..?Z and b in ?A..?Z,
    do: <<a + 127_397::utf8, b + 127_397::utf8>>

  def flag(_code), do: ""

  @doc "The invoice language to preselect for a client in this country."
  def default_language(code), do: Map.get(@default_languages, code, @fallback_language)

  # "Österreich" sorts with the O's, not after Z.
  defp sort_key(name) do
    name
    |> :unicode.characters_to_nfd_binary()
    |> String.replace(~r/\p{Mn}/u, "")
    |> String.downcase()
  end
end
