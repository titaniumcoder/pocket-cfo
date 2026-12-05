defmodule PocketCfoV2Web.IdentityLinkHTML do
  use PocketCfoV2Web, :html

  embed_templates "identity_link_html/*"

  @doc "The provider's display name, e.g. \"GitHub\"."
  def provider_name("github"), do: "GitHub"
  def provider_name(provider), do: String.capitalize(provider)

  attr :title, :string, required: true
  slot :inner_block, required: true

  def auth_box(assigns) do
    ~H"""
    <div class="mx-auto mt-6 w-full max-w-[420px] sm:mt-14">
      <div class="rounded-panel border border-hairline bg-surface p-6 sm:p-8">
        <h1 class="mb-3 text-center text-[1.625rem] font-bold leading-8 tracking-tight">{@title}</h1>
        {render_slot(@inner_block)}
      </div>
    </div>
    """
  end
end
