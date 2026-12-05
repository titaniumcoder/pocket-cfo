defmodule PocketCfoV2Web.IdentityLinkHTML do
  use PocketCfoV2Web, :html

  embed_templates "identity_link_html/*"

  @doc "The provider's display name, e.g. \"GitHub\"."
  def provider_name("github"), do: "GitHub"
  def provider_name(provider), do: String.capitalize(provider)
end
