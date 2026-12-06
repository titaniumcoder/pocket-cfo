defmodule PocketCfoV2.Clients.CountriesTest do
  use ExUnit.Case, async: true

  alias PocketCfoV2.Clients.Countries

  test "lists every ISO country, not a hand-picked few" do
    assert length(Countries.codes()) > 240
    assert "CH" in Countries.codes()
    assert "JP" in Countries.codes()
  end

  test "names countries in the invoice languages" do
    assert Countries.name("CH") == "Switzerland"
    assert Countries.name("CH", "de") == "Schweiz"
    assert Countries.name("CH", "fr") == "Suisse"
  end

  test "sorts accented names with their letter" do
    names = Countries.all("de") |> Enum.map(&elem(&1, 1))

    assert Enum.find_index(names, &(&1 == "Österreich")) <
             Enum.find_index(names, &(&1 == "Polen"))
  end

  test "preselects the country's official language we support, else English" do
    assert Countries.default_language("CH") == "de"
    assert Countries.default_language("BE") == "fr"
    assert Countries.default_language("RO") == "ro"
    assert Countries.default_language("PL") == "pl"
    assert Countries.default_language("BG") == "bg"
    assert Countries.default_language("JP") == "en"
    assert Countries.default_language("XX") == "en"
  end

  test "a country's flag is its emoji" do
    assert Countries.flag("CH") == "🇨🇭"
    assert Countries.flag("DE") == "🇩🇪"
    assert Countries.flag("ch") == ""
    assert Countries.flag(nil) == ""
  end
end
