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
          <:subtitle>Client {@client.number}</:subtitle>
          <:actions>
            <div class="flex items-center gap-2">
              <.button
                id="open-client-details"
                phx-click={open_details()}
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

        <section id="client-contact" class={panel()}>
          <h2 class={panel_title()}>Contact</h2>
          <dl class="mt-3 grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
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

        <section id="client-invoices" class={panel()}>
          <h2 class={panel_title()}>Invoices</h2>
        </section>
      </div>

      <div id="client-details" class="relative z-50 hidden">
        <div
          id="client-details-backdrop"
          class="fixed inset-0 bg-ink/20 backdrop-blur-[1px]"
          phx-click={close_details()}
          aria-hidden="true"
        />
        <aside
          id="client-details-panel"
          role="dialog"
          aria-modal="true"
          aria-labelledby="client-details-title"
          phx-window-keydown={close_details()}
          phx-key="Escape"
          class="fixed inset-y-0 right-0 flex w-full max-w-md flex-col border-l border-hairline bg-surface shadow-xl"
        >
          <div class="flex items-center justify-between border-b border-hairline px-6 py-4">
            <h2 id="client-details-title" class="font-semibold text-ink">Details</h2>
            <button
              id="close-client-details"
              type="button"
              phx-click={close_details()}
              class="rounded-field p-1.5 text-muted transition hover:bg-well hover:text-ink"
              aria-label="Close details"
            >
              <.icon name="hero-x-mark" class="size-5" />
            </button>
          </div>

          <div class="flex-1 space-y-7 overflow-y-auto px-6 py-6 text-sm">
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
              <address class="mt-3 not-italic leading-6">
                <div>{@client.address_line1}</div>
                <div :if={present?(@client.address_line2)}>{@client.address_line2}</div>
                <div>{@client.postal_code} {@client.city}</div>
                <div id="client-country">{Countries.name(@client.country_code)}</div>
              </address>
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
        </aside>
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

  # The sidebar opens and closes in the browser only, with focus moved into it and
  # given back to the Details button afterwards.
  defp open_details(js \\ %JS{}) do
    js
    |> JS.show(to: "#client-details")
    |> JS.show(
      to: "#client-details-backdrop",
      transition: {"transition-opacity ease-out duration-200", "opacity-0", "opacity-100"}
    )
    |> JS.show(
      to: "#client-details-panel",
      time: 200,
      transition:
        {"transition-transform ease-out duration-200", "translate-x-full", "translate-x-0"}
    )
    |> JS.add_class("overflow-hidden", to: "body")
    |> JS.focus_first(to: "#client-details-panel")
  end

  defp close_details(js \\ %JS{}) do
    js
    |> JS.hide(
      to: "#client-details-backdrop",
      transition: {"transition-opacity ease-in duration-150", "opacity-100", "opacity-0"}
    )
    |> JS.hide(
      to: "#client-details-panel",
      time: 150,
      transition:
        {"transition-transform ease-in duration-150", "translate-x-0", "translate-x-full"}
    )
    |> JS.hide(to: "#client-details", transition: {"duration-150", "", ""}, time: 150)
    |> JS.remove_class("overflow-hidden", to: "body")
    |> JS.focus(to: "#open-client-details")
  end

  defp back_link,
    do: "-mb-4 inline-flex items-center gap-1 text-sm text-muted transition hover:text-ink"

  defp panel, do: "rounded-panel border border-hairline bg-surface p-6"

  defp panel_title,
    do: "text-[0.8125rem] font-semibold uppercase tracking-[0.06em] text-muted"

  defp present?(value), do: value not in [nil, ""]

  defp optional(value), do: if(present?(value), do: value, else: "none")

  defp payment_terms(0), do: "due on receipt"
  defp payment_terms(1), do: "1 day"
  defp payment_terms(days), do: "#{days} days"
end
