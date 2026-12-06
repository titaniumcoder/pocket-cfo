defmodule PocketCfoV2.Clients.ClientNotifier do
  @moduledoc """
  Mails to a company's clients, sent in the company's name: the portal invitation and
  a new sign-in link the client asked for. Replies go to the owner.
  """
  import Swoosh.Email

  alias PocketCfoV2.Accounts.User
  alias PocketCfoV2.Clients.Client
  alias PocketCfoV2.Mailer
  alias PocketCfoV2.Portal.ClientToken

  @doc "The invitation to the client's portal, with its sign-in link."
  def deliver_portal_invitation(%Client{} = client, %User{} = owner, url) do
    sender = sender(owner)

    deliver(client, owner, "#{sender} invites you to your portal", """
    Hello #{client.legal_name},

    #{sender} invites you to your portal.
    Open it with this link:

    #{url}

    This link is valid for #{ClientToken.invite_validity_in_days()} days.
    Later you can ask for a new one.
    If you did not expect this mail, you can ignore it.
    """)
  end

  @doc "A new sign-in link the client asked for on the portal's sign-in page."
  def deliver_portal_link(%Client{} = client, %User{} = owner, url) do
    sender = sender(owner)

    deliver(client, owner, "Your link to #{sender}'s portal", """
    Hello #{client.legal_name},

    Here is your new link to #{sender}'s portal:

    #{url}

    This link is valid for #{ClientToken.invite_validity_in_days()} days.
    If you did not ask for it, you can ignore this mail.
    """)
  end

  defp sender(%User{} = owner), do: owner.name || owner.email

  defp deliver(client, owner, subject, body) do
    email =
      new()
      |> to(client.email)
      |> from(
        {sender(owner), Application.get_env(:pocket_cfo_v2, :mail_from, "noreply@example.com")}
      )
      |> reply_to(owner.email)
      |> subject(subject)
      |> text_body(body)

    with {:ok, _metadata} <- Mailer.deliver(email) do
      {:ok, email}
    end
  end
end
