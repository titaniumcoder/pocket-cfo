defmodule PocketCfoV2.Repo do
  use Ecto.Repo,
    otp_app: :pocket_cfo_v2,
    adapter: Ecto.Adapters.Postgres
end
