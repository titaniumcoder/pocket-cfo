defmodule PocketCfoV2.Cldr do
  @moduledoc """
  Unicode CLDR data for the invoice languages: country names per language and which
  languages a country speaks.
  """
  use Cldr,
    locales: ["en", "de", "fr", "bg", "ro", "pl"],
    default_locale: "en",
    providers: [Cldr.Territory]
end
