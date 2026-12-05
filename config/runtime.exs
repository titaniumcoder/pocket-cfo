import Config

# config/runtime.exs is executed for all environments, including
# during releases. It is executed after compilation and before the
# system starts, so it is typically used to load production configuration
# and secrets from environment variables or elsewhere. Do not define
# any compile-time configuration in here, as it won't be applied.
# The block below contains prod specific runtime configuration.

# ## Using releases
#
# If you use `mix release`, you need to explicitly enable the server
# by passing the PHX_SERVER=true when you start it:
#
#     PHX_SERVER=true bin/pocket_cfo_v2 start
#
# Alternatively, you can use `mix phx.gen.release` to generate a `bin/server`
# script that automatically sets the env var above.
if System.get_env("PHX_SERVER") do
  config :pocket_cfo_v2, PocketCfoV2Web.Endpoint, server: true
end

config :pocket_cfo_v2, PocketCfoV2Web.Endpoint,
  http: [port: String.to_integer(System.get_env("PORT", "4000"))]

# Values from the environment (in dev loaded from .env by mise).
env_list = fn name ->
  (System.get_env(name) || "")
  |> String.split(",", trim: true)
  |> Enum.map(&String.trim/1)
  |> Enum.reject(&(&1 == ""))
end

if config_env() != :test do
  config :pocket_cfo_v2, :oauth_providers,
    github: [
      strategy: PocketCfoV2Web.OAuth.Github,
      client_id: System.get_env("GITHUB_OAUTH_CLIENT_ID"),
      client_secret: System.get_env("GITHUB_OAUTH_CLIENT_SECRET"),
      allowed_logins: env_list.("GITHUB_ALLOWED_LOGINS")
    ]

  config :pocket_cfo_v2, PocketCfoV2.LLM,
    base_url: System.get_env("OPENAI_BASE_URL", "https://router.eu.requesty.ai/v1"),
    api_key: System.get_env("OPENAI_API_KEY"),
    model: System.get_env("OPENAI_MODEL")

  # Amazon SES settings; the prod mailer uses them, and `mix pocket.smoke`
  # uses them in dev to send one real test mail.
  config :pocket_cfo_v2, :ses,
    region: System.get_env("AWS_REGION", "eu-central-1"),
    access_key: System.get_env("AWS_ACCESS_KEY_ID"),
    secret: System.get_env("AWS_SECRET_ACCESS_KEY")

  config :pocket_cfo_v2, :mail_from, System.get_env("SES_FROM_EMAIL", "noreply@titaniumcoder.com")

  # Shown to users who need a person to sort out their account (e.g. after
  # declining to link a GitHub login).
  config :pocket_cfo_v2, :support_email, System.get_env("SUPPORT_EMAIL")
end

if config_env() == :dev do
  # Reload browser tabs when matching files change.
  config :pocket_cfo_v2, PocketCfoV2Web.Endpoint,
    live_reload: [
      web_console_logger: true,
      patterns: [
        # Static assets, except user uploads
        ~r"priv/static/(?!uploads/).*\.(js|css|png|jpeg|jpg|gif|svg)$"E,
        # Gettext translations
        ~r"priv/gettext/.*\.po$"E,
        # Router, Controllers, LiveViews and LiveComponents
        ~r"lib/pocket_cfo_v2_web/router\.ex$"E,
        ~r"lib/pocket_cfo_v2_web/(controllers|live|components)/.*\.(ex|heex)$"E
      ]
    ]
end

if config_env() == :prod do
  database_url =
    System.get_env("DATABASE_URL") ||
      raise """
      environment variable DATABASE_URL is missing.
      For example: ecto://USER:PASS@HOST/DATABASE
      """

  # Hosted Postgres URLs (Neon) carry libpq parameters such as
  # `?sslmode=require&channel_binding=require`. Ecto would pass them to
  # Postgrex as unknown string options (ArgumentError on connect), so drop the
  # query; TLS is configured explicitly below.
  database_url = database_url |> URI.parse() |> Map.put(:query, nil) |> URI.to_string()

  maybe_ipv6 = if System.get_env("ECTO_IPV6") in ~w(true 1), do: [:inet6], else: []

  config :pocket_cfo_v2, PocketCfoV2.Repo,
    # Neon (and most hosted Postgres) requires TLS. Ecto ignores `sslmode=` in
    # the URL, so enable it here: Postgrex then verifies the certificate
    # against the OS CA store and sends SNI, which Neon uses for routing.
    # DATABASE_SSL=false only for a database without TLS.
    ssl: System.get_env("DATABASE_SSL", "true") != "false",
    url: database_url,
    pool_size: String.to_integer(System.get_env("POOL_SIZE") || "10"),
    # For machines with several cores, consider starting multiple pools of `pool_size`
    # pool_count: 4,
    socket_options: maybe_ipv6

  # The secret key base is used to sign/encrypt cookies and other secrets.
  # A default value is used in config/dev.exs and config/test.exs but you
  # want to use a different value for prod and you most likely don't want
  # to check this value into version control, so we use an environment
  # variable instead.
  secret_key_base =
    System.get_env("SECRET_KEY_BASE") ||
      raise """
      environment variable SECRET_KEY_BASE is missing.
      You can generate one by calling: mix phx.gen.secret
      """

  for name <-
        ~w(GITHUB_OAUTH_CLIENT_ID GITHUB_OAUTH_CLIENT_SECRET AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY) do
    System.get_env(name) || raise "environment variable #{name} is missing."
  end

  config :pocket_cfo_v2, PocketCfoV2.Mailer,
    adapter: Swoosh.Adapters.AmazonSES,
    region: System.get_env("AWS_REGION", "eu-central-1"),
    access_key: System.fetch_env!("AWS_ACCESS_KEY_ID"),
    secret: System.fetch_env!("AWS_SECRET_ACCESS_KEY")

  host = System.get_env("PHX_HOST") || "example.com"

  config :pocket_cfo_v2, :dns_cluster_query, System.get_env("DNS_CLUSTER_QUERY")

  config :pocket_cfo_v2, PocketCfoV2Web.Endpoint,
    url: [host: host, port: 443, scheme: "https"],
    # LiveView sockets are accepted from the canonical host and, on Fly, from
    # the app's own <app>.fly.dev address.
    check_origin:
      Enum.reject(
        [
          "//#{host}",
          System.get_env("FLY_APP_NAME") && "//#{System.get_env("FLY_APP_NAME")}.fly.dev"
        ],
        &is_nil/1
      ),
    http: [
      # Enable IPv6 and bind on all interfaces.
      # Set it to  {0, 0, 0, 0, 0, 0, 0, 1} for local network only access.
      # See the documentation on https://bandit.hexdocs.pm/Bandit.html#t:options/0
      # for details about using IPv6 vs IPv4 and loopback vs public addresses.
      ip: {0, 0, 0, 0, 0, 0, 0, 0}
    ],
    secret_key_base: secret_key_base

  # ## SSL Support
  #
  # To get SSL working, you will need to add the `https` key
  # to your endpoint configuration:
  #
  #     config :pocket_cfo_v2, PocketCfoV2Web.Endpoint,
  #       https: [
  #         ...,
  #         port: 443,
  #         cipher_suite: :strong,
  #         keyfile: System.get_env("SOME_APP_SSL_KEY_PATH"),
  #         certfile: System.get_env("SOME_APP_SSL_CERT_PATH")
  #       ]
  #
  # The `cipher_suite` is set to `:strong` to support only the
  # latest and more secure SSL ciphers. This means old browsers
  # and clients may not be supported. You can set it to
  # `:compatible` for wider support.
  #
  # `:keyfile` and `:certfile` expect an absolute path to the key
  # and cert in disk or a relative path inside priv, for example
  # "priv/ssl/server.key". For all supported SSL configuration
  # options, see https://plug.hexdocs.pm/Plug.SSL.html#configure/1
  #
  # We also recommend setting `force_ssl` in your config/prod.exs,
  # ensuring no data is ever sent via http, always redirecting to https:
  #
  #     config :pocket_cfo_v2, PocketCfoV2Web.Endpoint,
  #       force_ssl: [hsts: true]
  #
  # Check `Plug.SSL` for all available options in `force_ssl`.

  # ## Configuring the mailer
  #
  # In production you need to configure the mailer to use a different adapter.
  # Here is an example configuration for Mailgun:
  #
  #     config :pocket_cfo_v2, PocketCfoV2.Mailer,
  #       adapter: Swoosh.Adapters.Mailgun,
  #       api_key: System.get_env("MAILGUN_API_KEY"),
  #       domain: System.get_env("MAILGUN_DOMAIN")
  #
  # Most non-SMTP adapters require an API client. Swoosh supports Req, Hackney,
  # and Finch out-of-the-box. This configuration is typically done at
  # compile-time in your config/prod.exs:
  #
  #     config :swoosh, :api_client, Swoosh.ApiClient.Req
  #
  # See https://swoosh.hexdocs.pm/Swoosh.html#module-installation for details.
end
