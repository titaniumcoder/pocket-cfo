defmodule PocketCfoV2.ClientsFixtures do
  @moduledoc """
  Test helpers for creating clients through `PocketCfoV2.Clients`.
  """

  alias PocketCfoV2.Clients

  def unique_client_email, do: "client#{System.unique_integer([:positive])}@example.com"

  def valid_client_attributes(attrs \\ %{}) do
    Enum.into(attrs, %{
      legal_name: "Acme Consulting GmbH",
      address_line1: "Ringstraße 1",
      postal_code: "1010",
      city: "Vienna",
      country_code: "AT",
      language: "de",
      payment_terms_days: 14,
      email: unique_client_email()
    })
  end

  def client_fixture(scope, attrs \\ %{}) do
    {:ok, client} = Clients.create_client(scope, valid_client_attributes(attrs))
    client
  end
end
