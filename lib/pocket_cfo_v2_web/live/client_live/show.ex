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

        <section id="client-contact" class={panel()}>
          <h2 class={panel_title()}>Contact</h2>
          <dl class={columns()}>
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
        </section>

        <section id="client-invoicing" class={panel()}>
          <h2 class={panel_title()}>Invoicing</h2>
          <dl class={columns()}>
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
            <div class="sm:col-span-2">
              <dt class="text-muted">Our own language</dt>
              <dd id="client-own-language" class="mt-0.5">
                {if @client.print_second_language, do: "printed additionally", else: "not printed"}
              </dd>
            </div>
          </dl>
        </section>

        <details id="client-address" class={["group", shell()]}>
          <summary class={summary()}>
            <span class={panel_title()}>Address</span>
            <span class="truncate text-sm text-muted group-open:hidden">
              {@client.city}, {Countries.name(@client.country_code)}
            </span>
            <.icon name="hero-chevron-down-micro" class={chevron()} />
          </summary>
          <address class="mt-3 px-6 pb-6 text-sm not-italic leading-6">
            <div>{@client.address_line1}</div>
            <div :if={present?(@client.address_line2)}>{@client.address_line2}</div>
            <div>{@client.postal_code} {@client.city}</div>
            <div id="client-country">{Countries.name(@client.country_code)}</div>
          </address>
        </details>

        <details id="client-tax-ids" class={["group", shell()]}>
          <summary class={summary()}>
            <span class={panel_title()}>Tax IDs</span>
            <.icon name="hero-chevron-down-micro" class={chevron()} />
          </summary>
          <dl class={[columns(), "px-6 pb-6"]}>
            <div>
              <dt class="text-muted">Tax ID</dt>
              <dd id="client-tax-id" class={["mt-0.5", !present?(@client.tax_id) && "text-muted"]}>
                {optional(@client.tax_id)}
              </dd>
            </div>
            <div>
              <dt class="text-muted">VAT ID</dt>
              <dd id="client-vat-id" class={["mt-0.5", !present?(@client.vat_id) && "text-muted"]}>
                {optional(@client.vat_id)}
              </dd>
            </div>
          </dl>
        </details>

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

  defp shell, do: "rounded-panel border border-hairline bg-surface"

  defp panel, do: [shell(), "p-6"]

  defp panel_title,
    do: "text-[0.8125rem] font-semibold uppercase tracking-[0.06em] text-muted"

  defp columns, do: "mt-3 grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2"

  defp summary,
    do:
      "flex cursor-pointer list-none items-center gap-3 rounded-panel p-6 group-open:pb-0 " <>
        "transition hover:bg-well/50 [&::-webkit-details-marker]:hidden"

  defp chevron,
    do: "ml-auto size-4 flex-none text-muted transition-transform group-open:rotate-180"

  defp present?(value), do: value not in [nil, ""]

  defp optional(value), do: if(present?(value), do: value, else: "none")

  defp payment_terms(0), do: "due on receipt"
  defp payment_terms(1), do: "1 day"
  defp payment_terms(days), do: "#{days} days"
end
