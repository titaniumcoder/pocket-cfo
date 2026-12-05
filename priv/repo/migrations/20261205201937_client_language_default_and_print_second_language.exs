defmodule PocketCfoV2.Repo.Migrations.ClientLanguageDefaultAndPrintSecondLanguage do
  use Ecto.Migration

  def change do
    alter table(:clients) do
      modify :language, :string,
        size: 2,
        null: false,
        default: "en",
        from: {:string, size: 2, null: false}

      add :print_second_language, :boolean, null: false, default: true
    end
  end
end
