import Config

# Configure your database
#
# The MIX_TEST_PARTITION environment variable can be used
# to provide built-in test partitioning in CI environment.
# Run `mix help test` for more information.
config :pocket_cfo_v2, PocketCfoV2.Repo,
  username: "postgres",
  password: "postgres",
  hostname: "localhost",
  database: "pocket_cfo_v2_test#{System.get_env("MIX_TEST_PARTITION")}",
  pool: Ecto.Adapters.SQL.Sandbox,
  pool_size: System.schedulers_online() * 2

# We don't run a server during test. If one is required,
# you can enable the server option below.
config :pocket_cfo_v2, PocketCfoV2Web.Endpoint,
  http: [ip: {127, 0, 0, 1}, port: 4002],
  secret_key_base: "JhYSDCFjT/oomINmozUHIqo0ghy1Z++Hf8wOsobs4+32wbeobXnbH4W6sg40mDHR",
  server: false

# In test we don't send emails
config :pocket_cfo_v2, PocketCfoV2.Mailer, adapter: Swoosh.Adapters.Test

# Disable swoosh api client as it is only required for production adapters
config :swoosh, :api_client, false

# Print only warnings and errors during test
config :logger, level: :warning

# Initialize plugs at runtime for faster test compilation
config :phoenix, :plug_init_mode, :runtime

# Enable helpful, but potentially expensive runtime checks
config :phoenix_live_view,
  enable_expensive_runtime_checks: true

# Sort query params output of verified routes for robust url comparisons
config :phoenix,
  sort_verified_routes_query_params: true

# OAuth in tests: GitHub's endpoints are answered by Req.Test stubs.
config :pocket_cfo_v2, :oauth_providers,
  github: [
    strategy: PocketCfoV2Web.OAuth.Github,
    client_id: "test-client-id",
    client_secret: "test-client-secret",
    allowed_logins: ["octocat"],
    http_adapter: {Assent.HTTPAdapter.Req, plug: {Req.Test, PocketCfoV2Web.OAuthStub}}
  ]

# Requesty / OpenAI-compatible LLM calls in tests go to a Req.Test stub.
config :pocket_cfo_v2, PocketCfoV2.LLM,
  base_url: "https://llm.test/v1",
  api_key: "test-key",
  model: "test-model",
  req_options: [plug: {Req.Test, PocketCfoV2.LLM}]

config :pocket_cfo_v2, :support_email, "support@example.com"
