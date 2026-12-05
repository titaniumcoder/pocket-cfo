defmodule PocketCfoV2Web.ClientLive.Show do
  @moduledoc """
  One client's page (`/clients/:id`): everything the company keeps about the client and
  the place their invoices will appear. Another company's client, or an unknown id, is
  "not found".
  """
  use PocketCfoV2Web, :live_view

  alias PocketCfoV2.Clients
  alias PocketCfoV2.Clients.{Client, Countries, Languages}

  @impl true
  def render(assigns) do
    ~H"""
    <Layouts.app flash={@flash} current_scope={@current_scope}>
      <div class="mx-auto max-w-2xl space-y-7">
        <.link id="back-to-clients" navigate={~p"/clients"} class={back_link()}>
          <.icon name="hero-arrow-left-micro" class="size-4" /> Clients
        </.link>
        <.header>
          <span id="client-name">{@client.legal_name}</span>
          <:subtitle>Client {@client.number}</:subtitle>
          <:actions>
            <.button id="edit-client" navigate={~p"/clients/#{@client}/edit"}>
              <.icon name="hero-pencil-square" class="size-4" /> Edit
            </.button>
          </:actions>
        </.header>

        <section id="client-address" class={panel()}>
          <h2 class={panel_title()}>Address</h2>
          <address class="mt-3 text-sm not-italic leading-6">
            <div>{@client.address_line1}</div>
            <div :if={present?(@client.address_line2)}>{@client.address_line2}</div>
            <div>{@client.postal_code} {@client.city}</div>
            <div id="client-country">{Countries.name(@client.country_code)}</div>
          </address>
        </section>

        <section id="client-contact" class={panel()}>
          <h2 class={panel_title()}>Contact</h2>
          <dl class={details()}>
            <dt class="text-muted">Contact email</dt>
            <dd id="client-email">
              <a href={"mailto:#{@client.email}"} class="hover:underline">{@client.email}</a>
            </dd>
            <dt class="text-muted">Billing email</dt>
            <dd id="client-billing-email">
              <%= if present?(@client.billing_email) do %>
                <a href={"mailto:#{@client.billing_email}"} class="hover:underline">
                  {@client.billing_email}
                </a>
              <% else %>
                <span class="text-muted">same as contact email</span>
              <% end %>
            </dd>
          </dl>
        </section>

        <section id="client-invoicing" class={panel()}>
          <h2 class={panel_title()}>Invoicing</h2>
          <dl class={details()}>
            <dt class="text-muted">Invoice language</dt>
            <dd id="client-language">{Languages.name(@client.language)}</dd>
            <dt class="text-muted">Second language</dt>
            <dd id="client-second-language">
              {if @client.print_second_language,
                do: "printed when the company has one",
                else: "not printed"}
            </dd>
            <dt class="text-muted">Payment terms</dt>
            <dd id="client-payment-terms">{payment_terms(@client.payment_terms_days)}</dd>
            <dt class="text-muted">Tax ID</dt>
            <dd id="client-tax-id" class={!present?(@client.tax_id) && "text-muted"}>
              {optional(@client.tax_id)}
            </dd>
            <dt class="text-muted">VAT ID</dt>
            <dd id="client-vat-id" class={!present?(@client.vat_id) && "text-muted"}>
              {optional(@client.vat_id)}
            </dd>
          </dl>
        </section>

        <section id="client-invoices" class={panel()}>
          <h2 class={panel_title()}>Invoices</h2>
        </section>
      </div>
    </Layouts.app>
    """
  end

  @impl true
  def mount(%{"id" => id}, _session, socket) do
    client =
      Clients.get_client(socket.assigns.current_scope, id) ||
        raise Ecto.NoResultsError, queryable: Client

    {:ok, assign(socket, client: client, page_title: client.legal_name)}
  end

  defp back_link,
    do: "-mb-4 inline-flex items-center gap-1 text-sm text-muted transition hover:text-ink"

  defp panel, do: "rounded-panel border border-hairline bg-surface p-6"

  defp panel_title,
    do: "text-[0.8125rem] font-semibold uppercase tracking-[0.06em] text-muted"

  defp details, do: "mt-3 grid grid-cols-[auto_1fr] gap-x-6 gap-y-2 text-sm"

  defp present?(value), do: value not in [nil, ""]

  defp optional(value), do: if(present?(value), do: value, else: "none")

  defp payment_terms(0), do: "due on receipt"
  defp payment_terms(1), do: "1 day"
  defp payment_terms(days), do: "#{days} days"
end
