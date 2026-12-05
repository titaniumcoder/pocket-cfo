defmodule PocketCfoV2Web.OAuth.Github do
  @moduledoc """
  GitHub OAuth strategy: `Assent.Strategy.Github`, plus every verified email
  of the account as the extra field `"verified_emails"`.

  The standard `"email"` claim stays the primary address (used when a new
  account is created); `"verified_emails"` lets an existing user who signed
  up with any of the account's verified addresses be linked.
  """
  use Assent.Strategy.OAuth2.Base

  alias Assent.Strategy.Github, as: AssentGithub

  alias Assent.Strategy.OAuth2

  @impl true
  defdelegate default_config(config), to: AssentGithub

  @impl true
  def fetch_user(config, access_token) do
    with {:ok, url} <- Assent.fetch_config(config, :user_emails_url),
         {:ok, user} <- OAuth2.fetch_user(config, access_token),
         {:ok, %{body: emails}} when is_list(emails) <-
           OAuth2.request(config, access_token, :get, url) do
      primary = Enum.find(emails, &(&1["primary"] == true)) || %{}

      {:ok,
       Map.merge(user, %{
         "email" => primary["email"],
         "email_verified" => primary["verified"] == true,
         "verified_emails" => for(%{"verified" => true, "email" => e} <- emails, do: e)
       })}
    else
      {:ok, response} -> {:error, {:unexpected_emails_response, response}}
      {:error, error} -> {:error, error}
    end
  end

  @impl true
  def normalize(config, user) do
    {:ok, claims} = AssentGithub.normalize(config, user)
    {:ok, claims, %{"verified_emails" => user["verified_emails"] || []}}
  end
end
