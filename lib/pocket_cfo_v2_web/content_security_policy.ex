defmodule PocketCfoV2Web.ContentSecurityPolicy do
  @moduledoc """
  Sets the Content-Security-Policy header for browser pages.

  Each request gets a fresh nonce in `conn.assigns.csp_nonce`. Inline
  `<script>` and `<style>` elements only run when they carry it (the theme
  script in the root layout, LiveDashboard's assets). Everything else must
  come from this origin, except GitHub avatars.

  Style *attributes* stay allowed (`style-src-attr 'unsafe-inline'`): LiveView
  and its JS commands set them, and they cannot run code.
  """
  @behaviour Plug

  import Plug.Conn

  @impl true
  def init(opts), do: opts

  @impl true
  def call(conn, _opts) do
    nonce = 18 |> :crypto.strong_rand_bytes() |> Base.encode64(padding: false)

    conn
    |> assign(:csp_nonce, nonce)
    |> put_resp_header("content-security-policy", policy(nonce))
  end

  defp policy(nonce) do
    Enum.join(
      [
        "default-src 'self'",
        "script-src 'self' 'nonce-#{nonce}'",
        "style-src 'self' 'nonce-#{nonce}'",
        "style-src-elem 'self' 'nonce-#{nonce}'",
        "style-src-attr 'unsafe-inline'",
        "img-src 'self' data: https://avatars.githubusercontent.com",
        "font-src 'self' data:",
        "connect-src 'self'",
        "object-src 'none'",
        "base-uri 'self'",
        "form-action 'self'",
        "frame-ancestors 'self'"
      ],
      "; "
    )
  end
end
