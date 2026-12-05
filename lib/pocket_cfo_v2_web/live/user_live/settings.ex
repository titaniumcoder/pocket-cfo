defmodule PocketCfoV2Web.UserLive.Settings do
  use PocketCfoV2Web, :live_view

  on_mount {PocketCfoV2Web.UserAuth, :require_sudo_mode}

  alias PocketCfoV2.Accounts

  @impl true
  def render(assigns) do
    ~H"""
    <Layouts.app flash={@flash} current_scope={@current_scope}>
      <div class="mx-auto max-w-2xl space-y-7">
        <.header>
          Account settings
          <:subtitle>Your sign-in email and the logins connected to it</:subtitle>
        </.header>

        <section class="rounded-panel border border-hairline bg-surface p-6">
          <h2 class="mb-4 text-[0.8125rem] font-semibold uppercase tracking-[0.06em] text-muted">
            Email
          </h2>
          <.form
            for={@email_form}
            id="email_form"
            phx-submit="update_email"
            phx-change="validate_email"
          >
            <.input
              field={@email_form[:email]}
              type="email"
              label="Email"
              autocomplete="username"
              spellcheck="false"
              required
            />
            <.button variant="primary" phx-disable-with="Changing...">Change email</.button>
          </.form>
        </section>

        <section id="connected-logins" class="rounded-panel border border-hairline bg-surface p-6">
          <h2 class="text-[0.8125rem] font-semibold uppercase tracking-[0.06em] text-muted">
            Connected logins
          </h2>
          <p class="mt-1 text-sm text-muted">
            The email link always works. A connected login is an extra way in.
          </p>

          <ul class="mt-4 divide-y divide-hairline">
            <li
              :for={identity <- @identities}
              id={"identity-#{identity.id}"}
              class="flex items-center gap-3 py-3"
            >
              <.icon name="hero-link" class="size-5 text-muted" />
              <div class="flex-1 text-sm">
                <span class="font-semibold">{provider_name(identity.provider)}</span>
                <span :if={identity.login} class="text-muted">{identity.login}</span>
              </div>
              <.button
                id={"disconnect-identity-#{identity.id}"}
                variant="ghost"
                phx-click="disconnect_identity"
                phx-value-id={identity.id}
                phx-disable-with="Disconnecting..."
              >
                Disconnect
              </.button>
            </li>
            <li :if={@identities == []} id="no-identities" class="py-3 text-sm text-muted">
              None. Use "Continue with GitHub" on the sign-in page to connect one;
              it is linked after you confirm a mail to this address.
            </li>
          </ul>
        </section>
      </div>
    </Layouts.app>
    """
  end

  @impl true
  def mount(%{"token" => token}, _session, socket) do
    socket =
      case Accounts.update_user_email(socket.assigns.current_scope.user, token) do
        {:ok, _user} ->
          put_flash(socket, :info, "Email changed successfully.")

        {:error, _} ->
          put_flash(socket, :error, "Email change link is invalid or it has expired.")
      end

    {:ok, push_navigate(socket, to: ~p"/users/settings")}
  end

  def mount(_params, _session, socket) do
    user = socket.assigns.current_scope.user
    email_changeset = Accounts.change_user_email(user, %{}, validate_unique: false)

    socket =
      socket
      |> assign(:page_title, "Settings")
      |> assign(:current_email, user.email)
      |> assign(:email_form, to_form(email_changeset))
      |> assign(:identities, Accounts.list_user_identities(socket.assigns.current_scope))

    {:ok, socket}
  end

  @impl true
  def handle_event("validate_email", params, socket) do
    %{"user" => user_params} = params

    email_form =
      socket.assigns.current_scope.user
      |> Accounts.change_user_email(user_params, validate_unique: false)
      |> Map.put(:action, :validate)
      |> to_form()

    {:noreply, assign(socket, email_form: email_form)}
  end

  def handle_event("disconnect_identity", %{"id" => id}, socket) do
    user = socket.assigns.current_scope.user
    true = Accounts.sudo_mode?(user)

    socket =
      case Accounts.delete_user_identity(socket.assigns.current_scope, id) do
        {:ok, identity} ->
          put_flash(socket, :info, "#{provider_name(identity.provider)} disconnected.")

        {:error, :not_found} ->
          put_flash(socket, :error, "That login is not connected to your account.")
      end

    {:noreply,
     assign(socket, :identities, Accounts.list_user_identities(socket.assigns.current_scope))}
  end

  def handle_event("update_email", params, socket) do
    %{"user" => user_params} = params
    user = socket.assigns.current_scope.user
    true = Accounts.sudo_mode?(user)

    case Accounts.change_user_email(user, user_params) do
      %{valid?: true} = changeset ->
        Accounts.deliver_user_update_email_instructions(
          Ecto.Changeset.apply_action!(changeset, :insert),
          user.email,
          &url(~p"/users/settings/confirm-email/#{&1}")
        )

        info = "A link to confirm your email change has been sent to the new address."
        {:noreply, socket |> put_flash(:info, info)}

      changeset ->
        {:noreply, assign(socket, :email_form, to_form(changeset, action: :insert))}
    end
  end

  defp provider_name("github"), do: "GitHub"
  defp provider_name(provider), do: String.capitalize(provider)
end
