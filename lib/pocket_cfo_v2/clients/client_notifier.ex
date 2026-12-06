defmodule PocketCfoV2.Clients.ClientNotifier do
  @moduledoc """
  Mails to a company's clients, sent in the company's name: the portal invitation.
  """
  import Swoosh.Email

  alias PocketCfoV2.Accounts.User
  alias PocketCfoV2.Clients.Client
  alias PocketCfoV2.Mailer
  alias PocketCfoV2.Portal.ClientToken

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

      #{sender} invites you to your portal.
      Open it with this link:

      #{url}

      This link is valid for #{ClientToken.invite_validity_in_days()} days.
      When it stops working, ask #{sender} to invite you again.
      If you did not expect this mail, you can ignore it.
      """)

    with {:ok, _metadata} <- Mailer.deliver(email) do
      {:ok, email}
    end
  end
end
