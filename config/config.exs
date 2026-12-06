# This file is responsible for configuring your application
# and its dependencies with the aid of the Config module.
#
# This configuration file is loaded before any dependency and
# is restricted to this project.

# General application configuration
import Config

config :pocket_cfo_v2, :scopes,
  user: [
    default: true,
    module: PocketCfoV2.Accounts.Scope,
    assign_key: :current_scope,
    access_path: [:user, :id],
    schema_key: :user_id,
    schema_type: :binary_id,
    schema_table: :users,
    test_data_fixture: PocketCfoV2.AccountsFixtures,
    test_setup_helper: :register_and_log_in_user
  ]

config :pocket_cfo_v2,
  ecto_repos: [PocketCfoV2.Repo],
  generators: [timestamp_type: :utc_datetime, binary_id: true]

# Every table gets a random UUID id, UUID foreign keys and utc_datetime timestamps
# without options in the migration, matching PocketCfoV2.Schema.
config :pocket_cfo_v2, PocketCfoV2.Repo,
  migration_primary_key: [type: :binary_id],
  migration_foreign_key: [type: :binary_id],
  migration_timestamps: [type: :utc_datetime]

# Configure the endpoint
config :pocket_cfo_v2, PocketCfoV2Web.Endpoint,
  url: [host: "localhost"],
  adapter: Bandit.PhoenixAdapter,
  render_errors: [
    formats: [html: PocketCfoV2Web.ErrorHTML, json: PocketCfoV2Web.ErrorJSON],
    layout: false
  ],
  pubsub_server: PocketCfoV2.PubSub,
  live_view: [signing_salt: "qMkfhssa"]

# Configure LiveView
config :phoenix_live_view,
  # the attribute set on all root tags. Used for Phoenix.LiveView.ColocatedCSS.
  root_tag_attribute: "phx-r"

# Configure the mailer
#
# By default it uses the "Local" adapter which stores the emails
# locally. You can see the emails in your browser, at "/dev/mailbox".
#
# For production it's recommended to configure a different adapter
# at the `config/runtime.exs`.
config :pocket_cfo_v2, PocketCfoV2.Mailer, adapter: Swoosh.Adapters.Local

# Configure esbuild (the version is required)
config :esbuild,
  version: "0.25.4",
  pocket_cfo_v2: [
    args:
      ~w(js/app.js --bundle --target=es2022 --outdir=../priv/static/assets/js --external:/fonts/* --external:/images/* --alias:@=.),
    cd: Path.expand("../assets", __DIR__),
    env: %{"NODE_PATH" => [Path.expand("../deps", __DIR__), Mix.Project.build_path()]}
  ]

# Configure tailwind (the version is required)
config :tailwind,
  version: "4.3.3",
  pocket_cfo_v2: [
    args: ~w(
      --input=assets/css/app.css
      --output=priv/static/assets/css/app.css
    ),
    cd: Path.expand("..", __DIR__),
    env: %{"NODE_PATH" => [Path.expand("../deps", __DIR__), Mix.Project.build_path()]}
  ]

# Configure Elixir's Logger
config :logger, :default_formatter,
  format: "$time $metadata[$level] $message\n",
  metadata: [:request_id]

# Use Jason for JSON parsing in Phoenix
config :phoenix, :json_library, Jason

# Country names and languages per country (Unicode CLDR)
config :ex_cldr, default_backend: PocketCfoV2.Cldr

# Import environment specific config. This must remain at the bottom
# of this file so it overrides the configuration defined above.
import_config "#{config_env()}.exs"
