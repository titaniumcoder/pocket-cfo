defmodule PocketCfoV2.Schema do
  @moduledoc """
  The schema setup every table shares: use it instead of `Ecto.Schema`.

      use PocketCfoV2.Schema

  Primary keys are random UUIDs (v4) that Ecto generates, so an id says nothing about
  how many records exist or which came first. Foreign keys are UUIDs to match, and
  timestamps are `:utc_datetime`. New migrations get the same columns by default
  through the Repo's `migration_primary_key` and `migration_foreign_key` settings.
  """

  defmacro __using__(_opts) do
    quote do
      use Ecto.Schema

      @primary_key {:id, :binary_id, autogenerate: true}
      @foreign_key_type :binary_id
      @timestamps_opts [type: :utc_datetime]
    end
  end
end
