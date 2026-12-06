defmodule PocketCfoV2.Clients.ClientNotifier do
  @moduledoc """
  Mails to a company's clients, sent in the company's name: the portal invitation.
  """
  import Swoosh.Email

  alias PocketCfoV2.Accounts.User
  alias PocketCfoV2.Clients.Client
  alias PocketCfoV2.Mailer

  @doc """
  The invitation to the client's portal, with its sign-in link, to the contact email.
  Replies go to the owner.
  """
  def deliver_portal_invitation(%Client{} = client, %User{} = owner, url) do
    sender = owner.name || owner.email

    email =
      new()
      |> to(client.email)
      |> from({sender, Application.get_env(:pocket_cfo_v2, :mail_from, "noreply@example.com")})
      |> reply_to(owner.email)
      |> subject("#{sender} invites you to your portal")
      |> text_body("""
      Hello #{client.legal_name},

      #{sender} invites you to your portal, where you will find what they send you.
      Open it with this link:

      #{url}

      Use this link to come back as often as you like for the next 14 days.
      Later you can ask for a new one.
      If you did not expect this mail, you can ignore it.
      """)

    with {:ok, _metadata} <- Mailer.deliver(email) do
      {:ok, email}
    end
  end
end
