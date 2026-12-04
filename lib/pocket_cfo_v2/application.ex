defmodule PocketCfoV2.Application do
  # See https://elixir.hexdocs.pm/Application.html
  # for more information on OTP Applications
  @moduledoc false

  use Application

  @impl true
  def start(_type, _args) do
    children = [
      PocketCfoV2Web.Telemetry,
      PocketCfoV2.Repo,
      {DNSCluster, query: Application.get_env(:pocket_cfo_v2, :dns_cluster_query) || :ignore},
      {Phoenix.PubSub, name: PocketCfoV2.PubSub},
      # Start a worker by calling: PocketCfoV2.Worker.start_link(arg)
      # {PocketCfoV2.Worker, arg},
      # Start to serve requests, typically the last entry
      PocketCfoV2Web.Endpoint
    ]

    # See https://elixir.hexdocs.pm/Supervisor.html
    # for other strategies and supported options
    opts = [strategy: :one_for_one, name: PocketCfoV2.Supervisor]
    Supervisor.start_link(children, opts)
  end

  # Tell Phoenix to update the endpoint configuration
  # whenever the application is updated.
  @impl true
  def config_change(changed, _new, removed) do
    PocketCfoV2Web.Endpoint.config_change(changed, removed)
    :ok
  end
end
