defmodule PocketCfoV2.Accounts.UserNotifier do
  @moduledoc """
  The account emails: login links, email-change confirmation and the
  confirmation for linking an external login.
  """
  import Swoosh.Email

  alias PocketCfoV2.Accounts.User
  alias PocketCfoV2.Mailer

  # Delivers the email using the application mailer.
  defp deliver(recipient, subject, body) do
    email =
      new()
      |> to(recipient)
      |> from(
        {"Pocket CFO", Application.get_env(:pocket_cfo_v2, :mail_from, "noreply@example.com")}
      )
      |> subject(subject)
      |> text_body(body)

    with {:ok, _metadata} <- Mailer.deliver(email) do
      {:ok, email}
    end
  end

  @doc """
  Deliver instructions to update a user email.
  """
  def deliver_update_email_instructions(user, url) do
    deliver(user.email, "Update email instructions", """

    ==============================

    Hi #{user.email},

    You can change your email by visiting the URL below:

    #{url}

    If you didn't request this change, please ignore this.

    ==============================
    """)
  end

  @doc """
  Deliver the link that confirms connecting an external login to the account.
  """
  def deliver_link_identity_instructions(user, provider, login, url) do
    provider_name = if provider == "github", do: "GitHub", else: String.capitalize(provider)

    deliver(user.email, "Link your #{provider_name} login", """

    ==============================

    Hi #{user.email},

    Someone signed in with the #{provider_name} account #{login} and asked to link
    it to your Pocket CFO account. To confirm, open the link below:

    #{url}

    The link is valid for 30 minutes. If this wasn't you, ignore this email;
    nothing is linked without it.

    ==============================
    """)
  end

  @doc """
  Deliver instructions to log in with a magic link.
  """
  def deliver_login_instructions(user, url) do
    case user do
      %User{confirmed_at: nil} -> deliver_confirmation_instructions(user, url)
      _ -> deliver_magic_link_instructions(user, url)
    end
  end

  defp deliver_magic_link_instructions(user, url) do
    deliver(user.email, "Log in instructions", """

    ==============================

    Hi #{user.email},

    You can log into your account by visiting the URL below:

    #{url}

    If you didn't request this email, please ignore this.

    ==============================
    """)
  end

  defp deliver_confirmation_instructions(user, url) do
    deliver(user.email, "Confirmation instructions", """

    ==============================

    Hi #{user.email},

    You can confirm your account by visiting the URL below:

    #{url}

    If you didn't create an account with us, please ignore this.

    ==============================
    """)
  end
end
