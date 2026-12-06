defmodule PocketCfoV2Web.ClientLive.Show do
  @moduledoc """
  One client's page (`/clients/:id`). The page itself keeps to what matters day to day:
  the email addresses and the place their invoices will appear. Invoicing settings,
  address and tax ids sit in a details sidebar opened from the header. Another
  company's client, or an unknown id, is "not found".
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
          <:actions>
            <div class="flex items-center gap-2">
              <.button
                id="open-client-details"
                phx-click={show_sidebar("client-details")}
                aria-controls="client-details"
                aria-haspopup="dialog"
              >
                <.icon name="hero-information-circle" class="size-4" /> Details
              </.button>
              <.button id="edit-client" navigate={~p"/clients/#{@client}/edit"}>
                <.icon name="hero-pencil-square" class="size-4" /> Edit
              </.button>
            </div>
          </:actions>
        </.header>

        <.card id="client-contact" title="Contact">
          <dl class="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
            <div>
              <dt class="text-muted">Contact email</dt>
              <dd id="client-email" class="mt-0.5 truncate">
                <a href={"mailto:#{@client.email}"} class="hover:underline">{@client.email}</a>
              </dd>
            </div>
            <div>
              <dt class="text-muted">Billing email</dt>
              <dd id="client-billing-email" class="mt-0.5 truncate">
                <%= if present?(@client.billing_email) do %>
                  <a href={"mailto:#{@client.billing_email}"} class="hover:underline">
                    {@client.billing_email}
                  </a>
                <% else %>
                  <span class="text-muted">same as contact email</span>
                <% end %>
              </dd>
            </div>
          </dl>
        </.card>

        <.card id="client-invoices" title="Invoices" />
      </div>

      <.sidebar id="client-details" title="Details">
        <div class="space-y-7">
          <section id="client-invoicing">
            <h3 class={panel_title()}>Invoicing</h3>
            <dl class="mt-3 space-y-3">
              <div>
                <dt class="text-muted">Invoice language</dt>
                <dd id="client-language" class="mt-0.5">{Languages.name(@client.language)}</dd>
              </div>
              <div>
                <dt class="text-muted">Payment terms</dt>
                <dd id="client-payment-terms" class="mt-0.5">
                  {payment_terms(@client.payment_terms_days)}
                </dd>
              </div>
            </dl>
            <div class="mt-3">
              <.input
                id="client-own-language"
                type="checkbox"
                name="print_second_language"
                value={@client.print_second_language}
                label="Print our own language additionally"
                disabled
              />
            </div>
          </section>

          <section id="client-address">
            <h3 class={panel_title()}>Address</h3>
            <address :if={address?(@client)} class="mt-3 not-italic leading-6">
              <div :if={present?(@client.address_line1)}>{@client.address_line1}</div>
              <div :if={present?(@client.address_line2)}>{@client.address_line2}</div>
              <div :if={present?(@client.postal_code) or present?(@client.city)}>
                {@client.postal_code} {@client.city}
              </div>
              <div :if={present?(@client.country_code)} id="client-country">
                {Countries.name(@client.country_code)}
              </div>
            </address>
            <p :if={!address?(@client)} id="client-no-address" class="mt-3 text-muted">
              No address
            </p>
          </section>

          <section id="client-tax-ids">
            <h3 class={panel_title()}>Tax IDs</h3>
            <dl class="mt-3 space-y-3">
              <div>
                <dt class="text-muted">Tax ID</dt>
                <dd
                  id="client-tax-id"
                  class={["mt-0.5", !present?(@client.tax_id) && "text-muted"]}
                >
                  {optional(@client.tax_id)}
                </dd>
              </div>
              <div>
                <dt class="text-muted">VAT ID</dt>
                <dd
                  id="client-vat-id"
                  class={["mt-0.5", !present?(@client.vat_id) && "text-muted"]}
                >
                  {optional(@client.vat_id)}
                </dd>
              </div>
            </dl>
          </section>
        </div>
      </.sidebar>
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

  defp panel_title,
    do: "text-[0.8125rem] font-semibold uppercase tracking-[0.06em] text-muted"

  defp present?(value), do: value not in [nil, ""]

  defp address?(client) do
    [
      client.address_line1,
      client.address_line2,
      client.postal_code,
      client.city,
      client.country_code
    ]
    |> Enum.any?(&present?/1)
  end

  defp optional(value), do: if(present?(value), do: value, else: "none")

  defp payment_terms(0), do: "due on receipt"
  defp payment_terms(1), do: "1 day"
  defp payment_terms(days), do: "#{days} days"
end
