defmodule PocketCfoV2Web.UserLive.Login do
  use PocketCfoV2Web, :live_view

  alias PocketCfoV2.Accounts

  @impl true
  def render(assigns) do
    ~H"""
    <Layouts.app flash={@flash} current_scope={@current_scope}>
      <div class="mx-auto mt-6 w-full max-w-[420px] sm:mt-14">
        <div class="rounded-panel border border-hairline bg-surface p-6 sm:p-8">
          <div class="mb-6 text-center">
            <h1 class="text-[1.625rem] font-bold leading-8 tracking-tight">
              {if @current_scope, do: "Confirm it's you", else: "Sign in"}
            </h1>
            <p class="mt-1 text-sm text-muted">
              <%= if @current_scope do %>
                Sign in again to change sensitive account settings.
              <% else %>
                Your books, invoices and hours, in one quiet place.
              <% end %>
            </p>
          </div>

          <.button
            id="github-login"
            href={~p"/auth/github"}
            variant="ink"
            class="w-full gap-2.5"
          >
            <svg viewBox="0 0 16 16" aria-hidden="true" class="size-5 fill-current">
              <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.013 8.013 0 0016 8c0-4.42-3.58-8-8-8z" />
            </svg>
            Continue with GitHub
          </.button>

          <div class="my-6 flex items-center gap-3 text-xs uppercase tracking-wider text-muted">
            <span class="h-px flex-1 bg-hairline" /> or <span class="h-px flex-1 bg-hairline" />
          </div>

          <.form
            for={@form}
            id="login_form_magic"
            action={~p"/users/log-in"}
            phx-submit="submit_magic"
          >
            <.input
              readonly={!!@current_scope}
              field={@form[:email]}
              type="email"
              label="Email"
              autocomplete="username"
              spellcheck="false"
              required
            />
            <.button
              variant="primary"
              class="w-full"
              phx-disable-with="Sending..."
              id="magic-link-submit"
            >
              Email me a login link
            </.button>
          </.form>

          <div
            :if={local_mail_adapter?()}
            class="mt-6 flex gap-2 rounded-field bg-primary-soft px-3 py-2.5 text-xs text-ink"
          >
            <.icon name="hero-information-circle" class="size-4 shrink-0 text-primary" />
            <p>
              Local mail adapter: sent mails appear in <.link
                href="/dev/mailbox"
                class="font-semibold underline"
              >the dev mailbox</.link>.
            </p>
          </div>
        </div>
      </div>
    </Layouts.app>
    """
  end

  @impl true
  def mount(_params, _session, socket) do
    email =
      Phoenix.Flash.get(socket.assigns.flash, :email) ||
        get_in(socket.assigns, [:current_scope, Access.key(:user), Access.key(:email)])

    form = to_form(%{"email" => email}, as: "user", id: "login_form_magic")

    {:ok, assign(socket, page_title: "Log in", form: form)}
  end

  @impl true
  def handle_event("submit_magic", %{"user" => %{"email" => email}}, socket) do
    if user = Accounts.get_user_by_email(email) do
      Accounts.deliver_login_instructions(
        user,
        &url(~p"/users/log-in/#{&1}")
      )
    end

    info =
      "If your email is in our system, you will receive instructions for logging in shortly."

    {:noreply,
     socket
     |> put_flash(:info, info)
     |> push_navigate(to: ~p"/users/log-in")}
  end

  defp local_mail_adapter? do
    Application.get_env(:pocket_cfo_v2, PocketCfoV2.Mailer)[:adapter] == Swoosh.Adapters.Local
  end
end
