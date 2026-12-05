defmodule PocketCfoV2Web.ClientLive.Form do
  @moduledoc """
  Create (`/clients/new`) and edit (`/clients/:id/edit`) one client of the signed-in
  company. Another company's client, or an unknown id, is "not found".
  """
  use PocketCfoV2Web, :live_view

  alias PocketCfoV2.Clients
  alias PocketCfoV2.Clients.{Client, Countries, Languages}

  # The client list comes with its own card; until then this path has no page.
  @client_list_path "/clients"

  @impl true
  def render(assigns) do
    ~H"""
    <Layouts.app flash={@flash} current_scope={@current_scope}>
      <div class="mx-auto max-w-2xl space-y-7">
        <.header>
          {@heading}
          <:subtitle>
            <span :if={@client.number} id="client-number">Client {@client.number}</span>
            <span :if={!@client.number}>The number is given when you save.</span>
          </:subtitle>
        </.header>

        <.form for={@form} id="client-form" phx-change="validate" phx-submit="save" class="space-y-7">
          <section class="rounded-panel border border-hairline bg-surface p-6">
            <h2 class={section_title()}>Company</h2>
            <.input
              field={@form[:legal_name]}
              label="Legal name"
              required
              phx-mounted={JS.focus()}
            />
            <div class="grid gap-x-4 sm:grid-cols-2">
              <.input field={@form[:tax_id]} label="Tax ID" placeholder="optional" />
              <.input field={@form[:vat_id]} label="VAT ID" placeholder="optional" />
            </div>
          </section>

          <section class="rounded-panel border border-hairline bg-surface p-6">
            <h2 class={section_title()}>Address</h2>
            <.input field={@form[:address_line1]} label="Street and number" required />
            <.input field={@form[:address_line2]} label="Address line 2" placeholder="optional" />
            <div class="grid gap-x-4 sm:grid-cols-[10rem_1fr]">
              <.input field={@form[:postal_code]} label="Postal code" required />
              <.input field={@form[:city]} label="City" required />
            </div>
            <.input
              field={@form[:country_code]}
              type="select"
              label="Country"
              prompt="Choose a country"
              options={country_options()}
              required
            />
          </section>

          <section class="rounded-panel border border-hairline bg-surface p-6">
            <h2 class={section_title()}>Contact</h2>
            <.input
              field={@form[:email]}
              type="email"
              label="Contact email"
              spellcheck="false"
              required
            />
            <p class="-mt-2 mb-4 text-sm text-muted">
              Unique among your clients; later the address they sign in to their portal with.
            </p>
            <.input
              field={@form[:billing_email]}
              type="email"
              label="Billing email"
              spellcheck="false"
              placeholder="optional, invoices go to the contact email without it"
            />
          </section>

          <section class="rounded-panel border border-hairline bg-surface p-6">
            <h2 class={section_title()}>Invoicing</h2>
            <.input
              field={@form[:language]}
              type="select"
              label="Invoice language"
              prompt="Choose a language"
              options={language_options()}
              required
            />
            <.input
              field={@form[:payment_terms_days]}
              type="number"
              label="Payment terms (days)"
              min="0"
              max="365"
              required
            />
            <.input
              field={@form[:print_second_language]}
              type="checkbox"
              label="Print the company's second language on invoices"
            />
          </section>

          <div class="flex items-center justify-end gap-3">
            <.button id="save-client" variant="primary" phx-disable-with="Saving...">
              {if @live_action == :new, do: "Create client", else: "Save changes"}
            </.button>
          </div>
        </.form>
      </div>
    </Layouts.app>
    """
  end

  @impl true
  def mount(params, _session, socket) do
    {:ok, apply_action(socket, socket.assigns.live_action, params)}
  end

  defp apply_action(socket, :new, _params) do
    client = %Client{}

    socket
    |> assign(page_title: "New client", heading: "New client", client: client)
    |> assign_form(Clients.change_client(socket.assigns.current_scope, client))
  end

  defp apply_action(socket, :edit, %{"id" => id}) do
    client =
      Clients.get_client(socket.assigns.current_scope, id) ||
        raise Ecto.NoResultsError, queryable: Client

    socket
    |> assign(page_title: client.legal_name, heading: client.legal_name, client: client)
    |> assign_form(Clients.change_client(socket.assigns.current_scope, client))
  end

  @impl true
  def handle_event("validate", %{"client" => params} = event, socket) do
    params = preselect_language(params, event["_target"])
    changeset = Clients.change_client(socket.assigns.current_scope, socket.assigns.client, params)
    {:noreply, assign_form(socket, Map.put(changeset, :action, :validate))}
  end

  def handle_event("save", %{"client" => params}, socket) do
    save(socket, socket.assigns.live_action, params)
  end

  defp save(socket, :new, params) do
    case Clients.create_client(socket.assigns.current_scope, params) do
      {:ok, client} ->
        {:noreply,
         socket
         |> put_flash(:info, "Client #{client.number} created.")
         |> push_navigate(to: @client_list_path)}

      {:error, changeset} ->
        {:noreply, assign_form(socket, changeset)}
    end
  end

  defp save(socket, :edit, params) do
    case Clients.update_client(socket.assigns.current_scope, socket.assigns.client, params) do
      {:ok, client} ->
        {:noreply,
         socket
         |> put_flash(:info, "Changes saved.")
         |> assign(client: client, heading: client.legal_name, page_title: client.legal_name)
         |> assign_form(Clients.change_client(socket.assigns.current_scope, client))}

      {:error, %Ecto.Changeset{} = changeset} ->
        {:noreply, assign_form(socket, changeset)}
    end
  end

  # Choosing a country picks its invoice language; the owner can still change it.
  defp preselect_language(%{"country_code" => code} = params, ["client", "country_code"])
       when code != "" do
    Map.put(params, "language", Countries.default_language(code))
  end

  defp preselect_language(params, _target), do: params

  defp assign_form(socket, changeset), do: assign(socket, :form, to_form(changeset))

  defp section_title,
    do: "mb-4 text-[0.8125rem] font-semibold uppercase tracking-[0.06em] text-muted"

  defp country_options, do: Enum.map(Countries.all(), fn {code, name} -> {name, code} end)
  defp language_options, do: Enum.map(Languages.all(), fn {code, name} -> {name, code} end)
end
