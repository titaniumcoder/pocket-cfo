defmodule PocketCfoV2Web.CoreComponents do
  @moduledoc """
  Provides core UI components.

  At first glance, this module may seem daunting, but its goal is to provide
  core building blocks for your application, such as tables, forms, and
  inputs. The components consist mostly of markup and are well-documented
  with doc strings and declarative assigns. You may customize and style
  them in any way you want, based on your application growth and needs.

  The foundation for styling is Tailwind CSS, a utility-first CSS framework,
  augmented with daisyUI, a Tailwind CSS plugin that provides UI components
  and themes. Here are useful references:

    * [daisyUI](https://daisyui.com/docs/intro/) - a good place to get
      started and see the available components.

    * [Tailwind CSS](https://tailwindcss.com) - the foundational framework
      we build on. You will use it for layout, sizing, flexbox, grid, and
      spacing.

    * [Heroicons](https://heroicons.com) - see `icon/1` for usage.

    * [Phoenix.Component](https://phoenix-live-view.hexdocs.pm/Phoenix.Component.html) -
      the component system used by Phoenix. Some components, such as `<.link>`
      and `<.form>`, are defined there.

  """
  use Phoenix.Component
  use Gettext, backend: PocketCfoV2Web.Gettext

  alias Phoenix.HTML.Form
  alias Phoenix.LiveView.JS

  @doc """
  Renders flash notices as toasts.

  Toasts live in the column of `Layouts.flash_group/1`, so several stack below
  each other and the rest move up when one closes. Info toasts close on their
  own after `:autodismiss` milliseconds; a bar along the bottom fills up until
  then. Clicking an info toast keeps it open (the bar goes away); the close
  button still closes it. Errors stay until closed.

  ## Examples

      <.flash kind={:info} flash={@flash} />
      <.flash
        id="welcome-back"
        kind={:info}
        phx-mounted={show("#welcome-back") |> JS.remove_attribute("hidden")}
        hidden
      >
        Welcome Back!
      </.flash>
  """
  attr :id, :string, doc: "the optional id of flash container"
  attr :flash, :map, default: %{}, doc: "the map of flash messages to display"
  attr :title, :string, default: nil
  attr :kind, :atom, values: [:info, :error], doc: "used for styling and flash lookup"

  attr :autodismiss, :integer,
    default: 6000,
    doc: "milliseconds before an info toast closes on its own; errors never do"

  attr :rest, :global, doc: "the arbitrary HTML attributes to add to the flash container"

  slot :inner_block, doc: "the optional inner block that renders the flash message"

  def flash(assigns) do
    assigns =
      assigns
      |> assign_new(:id, fn -> "flash-#{assigns.kind}" end)
      |> assign(:auto?, assigns.kind == :info)

    assigns = assign(assigns, :dismiss, dismiss_flash(assigns.id, assigns.kind))

    ~H"""
    <div
      :if={msg = render_slot(@inner_block) || Phoenix.Flash.get(@flash, @kind)}
      id={@id}
      role="alert"
      phx-hook=".Toast"
      data-msg={Phoenix.Flash.get(@flash, @kind)}
      data-autodismiss={@auto? && "true"}
      data-dismiss={@dismiss}
      style={@auto? && "--toast-ms: #{@autodismiss}ms"}
      class={[
        "pointer-events-auto relative w-full overflow-hidden rounded-panel border border-hairline",
        "border-l-4 bg-surface text-sm text-ink shadow-lg shadow-black/5 animate-flash-in sm:w-96",
        @kind == :info && "border-l-primary",
        @kind == :error && "border-l-danger"
      ]}
      {@rest}
    >
      <div class="flex items-start gap-3 px-4 py-3">
        <.icon
          :if={@kind == :info}
          name="hero-information-circle"
          class="size-5 shrink-0 text-primary"
        />
        <.icon
          :if={@kind == :error}
          name="hero-exclamation-circle"
          class="size-5 shrink-0 text-danger"
        />
        <div>
          <p :if={@title} class="font-semibold">{@title}</p>
          <p>{msg}</p>
        </div>
        <div class="flex-1" />
        <button
          type="button"
          data-toast-close
          phx-click={@dismiss}
          class="group -m-1 self-start cursor-pointer rounded-full p-1 transition hover:bg-well"
          aria-label={gettext("close")}
        >
          <.icon name="hero-x-mark" class="size-5 opacity-40 group-hover:opacity-70" />
        </button>
      </div>
      <div
        :if={@auto?}
        data-toast-track
        aria-hidden="true"
        class="absolute inset-x-0 bottom-0 h-0.5 bg-primary/15"
      >
        <div data-toast-bar class="h-full origin-left bg-primary/70 animate-toast-bar" />
      </div>
    </div>
    <script :type={Phoenix.LiveView.ColocatedHook} name=".Toast">
      // Info toasts close themselves when the bar has filled (animationend),
      // unless the person clicked the toast, which keeps it open.
      export default {
        mounted() {
          this.el.addEventListener("click", e => {
            if (!e.target.closest("[data-toast-close]")) this.pin()
          })
          this.start()
        },
        updated() {
          if (this.pinned) this.hideTrack()
          else if (this.el.dataset.msg !== this.msg) this.start()
        },
        start() {
          this.msg = this.el.dataset.msg
          const bar = this.el.querySelector("[data-toast-bar]")
          if (!bar || !this.el.dataset.autodismiss) return
          bar.style.animation = "none"
          void bar.offsetWidth
          bar.style.animation = ""
          bar.onanimationend = () => {
            if (!this.pinned) this.js().exec(this.el.dataset.dismiss)
          }
        },
        pin() {
          if (!this.el.dataset.autodismiss || this.pinned) return
          this.pinned = true
          this.hideTrack()
        },
        hideTrack() {
          const track = this.el.querySelector("[data-toast-track]")
          if (track) track.hidden = true
        }
      }
    </script>
    """
  end

  # Clears the flash on the server (LiveView) and collapses the toast, so the
  # toasts below slide up into its place.
  defp dismiss_flash(id, kind) do
    "lv:clear-flash"
    |> JS.push(value: %{key: kind})
    |> JS.hide(
      to: "##{id}",
      time: 200,
      transition:
        {"transition-all ease-in duration-200", "opacity-100 max-h-40",
         "opacity-0 max-h-0 -mb-2 border-y-0"}
    )
  end

  @doc """
  Renders a button with navigation support.

  ## Examples

      <.button>Send!</.button>
      <.button phx-click="go" variant="primary">Send!</.button>
      <.button navigate={~p"/"}>Home</.button>
  """
  attr :rest, :global, include: ~w(href navigate patch method download name value disabled)
  attr :class, :any, default: nil, doc: "extra classes, appended to the variant styles"
  attr :variant, :string, values: ~w(primary secondary ghost ink)
  slot :inner_block, required: true

  def button(%{rest: rest} = assigns) do
    variants = %{
      "primary" => "bg-primary text-on-primary hover:bg-primary-hover",
      "secondary" => "bg-surface text-ink border border-outline hover:bg-well",
      "ghost" => "text-muted hover:bg-well hover:text-ink",
      "ink" => "bg-ink text-canvas hover:opacity-90",
      nil => "bg-surface text-ink border border-outline hover:bg-well"
    }

    # Unlike the generator default, a given `class` is appended to the variant
    # styles (e.g. `class="w-full"`), not a replacement for them.
    assigns =
      assign(assigns, :class, [
        "inline-flex items-center justify-center gap-2 rounded-field px-4 py-2.5 text-sm font-semibold",
        "cursor-pointer transition duration-150 active:translate-y-px",
        "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
        "disabled:opacity-50 disabled:cursor-not-allowed phx-submit-loading:opacity-60",
        Map.fetch!(variants, assigns[:variant]),
        assigns[:class]
      ])

    if rest[:href] || rest[:navigate] || rest[:patch] do
      ~H"""
      <.link class={@class} {@rest}>
        {render_slot(@inner_block)}
      </.link>
      """
    else
      ~H"""
      <button class={@class} {@rest}>
        {render_slot(@inner_block)}
      </button>
      """
    end
  end

  @doc """
  Renders an input with label and error messages.

  A `Phoenix.HTML.FormField` may be passed as argument,
  which is used to retrieve the input name, id, and values.
  Otherwise all attributes may be passed explicitly.

  ## Types

  This function accepts all HTML input types, considering that:

    * You may also set `type="select"` to render a `<select>` tag

    * `type="checkbox"` is used exclusively to render boolean values

    * For live file uploads, see `Phoenix.Component.live_file_input/1`

  See https://developer.mozilla.org/en-US/docs/Web/HTML/Element/input
  for more information. Unsupported types, such as radio, are best
  written directly in your templates.

  ## Examples

  ```heex
  <.input field={@form[:email]} type="email" />
  <.input name="my-input" errors={["oh no!"]} />
  ```

  ## Select type

  When using `type="select"`, you must pass the `options` and optionally
  a `value` to mark which option should be preselected.

  ```heex
  <.input field={@form[:user_type]} type="select" options={["Admin": "admin", "User": "user"]} />
  ```

  For more information on what kind of data can be passed to `options` see
  [`options_for_select`](https://phoenix-html.hexdocs.pm/Phoenix.HTML.Form.html#options_for_select/2).
  """
  attr :id, :any, default: nil
  attr :name, :any
  attr :label, :string, default: nil
  attr :value, :any

  attr :type, :string,
    default: "text",
    values: ~w(checkbox color date datetime-local email file month number password
               search select tel text textarea time url week hidden)

  attr :field, Phoenix.HTML.FormField,
    doc: "a form field struct retrieved from the form, for example: @form[:email]"

  attr :errors, :list, default: []
  attr :checked, :boolean, doc: "the checked flag for checkbox inputs"
  attr :prompt, :string, default: nil, doc: "the prompt for select inputs"
  attr :options, :list, doc: "the options to pass to Phoenix.HTML.Form.options_for_select/2"
  attr :multiple, :boolean, default: false, doc: "the multiple flag for select inputs"
  attr :class, :any, default: nil, doc: "the input class to use over defaults"
  attr :error_class, :any, default: nil, doc: "the input error class to use over defaults"

  attr :rest, :global,
    include: ~w(accept autocomplete capture cols disabled form list max maxlength min minlength
                multiple pattern placeholder readonly required rows size step)

  def input(%{field: %Phoenix.HTML.FormField{} = field} = assigns) do
    errors = if Phoenix.Component.used_input?(field), do: field.errors, else: []

    assigns
    |> assign(field: nil, id: assigns.id || field.id)
    |> assign(:errors, Enum.map(errors, &translate_error(&1)))
    |> assign_new(:name, fn -> if assigns.multiple, do: field.name <> "[]", else: field.name end)
    |> assign_new(:value, fn -> field.value end)
    |> input()
  end

  def input(%{type: "hidden"} = assigns) do
    ~H"""
    <input type="hidden" id={@id} name={@name} value={@value} {@rest} />
    """
  end

  def input(%{type: "checkbox"} = assigns) do
    assigns =
      assign_new(assigns, :checked, fn ->
        Form.normalize_value("checkbox", assigns[:value])
      end)

    ~H"""
    <div class="mb-4">
      <label for={@id}>
        <input
          type="hidden"
          name={@name}
          value="false"
          disabled={@rest[:disabled]}
          form={@rest[:form]}
        />
        <span class="flex items-center gap-2 text-sm text-ink">
          <input
            type="checkbox"
            id={@id}
            name={@name}
            value="true"
            checked={@checked}
            class={@class || "size-4 rounded accent-primary"}
            {@rest}
          />{@label}
        </span>
      </label>
      <.error :for={msg <- @errors}>{msg}</.error>
    </div>
    """
  end

  def input(%{type: "select"} = assigns) do
    ~H"""
    <div class="mb-4">
      <label for={@id}>
        <.field_label label={@label} required={@rest[:required]} />
        <select
          id={@id}
          name={@name}
          class={[@class || "w-full field", @errors != [] && (@error_class || "field-error")]}
          multiple={@multiple}
          {@rest}
        >
          <option :if={@prompt} value="">{@prompt}</option>
          {Form.options_for_select(@options, @value)}
        </select>
      </label>
      <.error :for={msg <- @errors}>{msg}</.error>
    </div>
    """
  end

  def input(%{type: "textarea"} = assigns) do
    ~H"""
    <div class="mb-4">
      <label for={@id}>
        <.field_label label={@label} required={@rest[:required]} />
        <textarea
          id={@id}
          name={@name}
          class={[
            @class || "w-full field min-h-24",
            @errors != [] && (@error_class || "field-error")
          ]}
          {@rest}
        >{Form.normalize_value("textarea", @value)}</textarea>
      </label>
      <.error :for={msg <- @errors}>{msg}</.error>
    </div>
    """
  end

  # All other inputs text, datetime-local, url, password, etc. are handled here...
  def input(assigns) do
    ~H"""
    <div class="mb-4">
      <label for={@id}>
        <.field_label label={@label} required={@rest[:required]} />
        <input
          type={@type}
          name={@name}
          id={@id}
          value={Form.normalize_value(@type, @value)}
          class={[
            @class || "w-full field",
            @errors != [] && (@error_class || "field-error")
          ]}
          {@rest}
        />
      </label>
      <.error :for={msg <- @errors}>{msg}</.error>
    </div>
    """
  end

  # The label above an input; a required field gets a star, which screen readers skip because
  # the input itself carries `required`.
  attr :label, :string, default: nil
  attr :required, :boolean, default: false

  defp field_label(assigns) do
    ~H"""
    <span :if={@label} class="block mb-1.5 text-sm font-medium text-ink">
      {@label}<span :if={@required} class="ml-0.5 text-danger" aria-hidden="true">*</span>
    </span>
    """
  end

  # Helper used by inputs to generate form errors
  defp error(assigns) do
    ~H"""
    <p class="mt-1.5 flex gap-1.5 items-center text-sm text-danger">
      <.icon name="hero-exclamation-circle" class="size-4" />
      {render_slot(@inner_block)}
    </p>
    """
  end

  @doc """
  Renders a header with title.
  """
  slot :inner_block, required: true
  slot :subtitle
  slot :actions

  def header(assigns) do
    ~H"""
    <header class={[@actions != [] && "flex items-center justify-between gap-6", "pb-4"]}>
      <div>
        <h1 class="text-[1.625rem] font-bold leading-8 tracking-tight text-ink">
          {render_slot(@inner_block)}
        </h1>
        <p :if={@subtitle != []} class="mt-1 text-sm text-muted">
          {render_slot(@subtitle)}
        </p>
      </div>
      <div class="flex-none">{render_slot(@actions)}</div>
    </header>
    """
  end

  @doc """
  Renders a titled card, the app's standard panel.

  With `collapsible`, the title becomes a toggle that folds the card away; `open`
  sets whether it starts open. Folding uses the browser's own `<details>`, so it works
  from the keyboard and before LiveView connects, and the owner's choice survives
  re-renders.

  `level` is the title's heading level. Sections of a page use the default, 2 (or 3
  inside another section), with the small uppercase title. Level 1 is for a page that
  is a single card, such as sign-in: the title is the page heading, large and
  centered.

  ## Examples

      <.card id="client-contact" title="Contact">...</.card>

      <.card id="client-address" title="Address" collapsible open={false}>
        <:subtitle>Where invoices are sent</:subtitle>
        ...
      </.card>

      <.card title="Sign in" level={1}>...</.card>
  """
  attr :id, :string, default: nil
  attr :title, :string, required: true
  attr :level, :integer, default: 2, values: [1, 2, 3], doc: "the title's heading level"
  attr :collapsible, :boolean, default: false
  attr :open, :boolean, default: true, doc: "whether a collapsible card starts open"
  attr :class, :any, default: nil, doc: "extra classes for the card itself"
  attr :rest, :global
  slot :subtitle, doc: "one line of explanation under the title"
  slot :inner_block, doc: "the content; a card without it shows only its title"

  def card(%{collapsible: true} = assigns) do
    ~H"""
    <details
      id={@id}
      open={@open}
      phx-mounted={JS.ignore_attributes(["open"])}
      class={["group", card_class(), @class]}
      {@rest}
    >
      <summary class={[
        "flex cursor-pointer list-none items-center gap-3 rounded-panel p-6 group-open:pb-0",
        "transition-colors hover:bg-well/50 [&::-webkit-details-marker]:hidden",
        "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
      ]}>
        <.card_heading title={@title} level={@level} subtitle={@subtitle} class="min-w-0 flex-1" />
        <.icon
          name="hero-chevron-down-micro"
          class="size-4 flex-none text-muted transition-transform duration-200 group-open:rotate-180"
        />
      </summary>
      <div :if={@inner_block != []} class="px-6 pt-4 pb-6">{render_slot(@inner_block)}</div>
    </details>
    """
  end

  def card(assigns) do
    ~H"""
    <section id={@id} class={[card_class(), "p-6", @class]} {@rest}>
      <.card_heading title={@title} level={@level} subtitle={@subtitle} />
      <div :if={@inner_block != []} class={if(@level == 1, do: "mt-6", else: "mt-4")}>
        {render_slot(@inner_block)}
      </div>
    </section>
    """
  end

  attr :title, :string, required: true
  attr :level, :integer, required: true
  attr :subtitle, :list, required: true
  attr :class, :any, default: nil

  defp card_heading(assigns) do
    ~H"""
    <div class={[@level == 1 && "text-center", @class]}>
      <.dynamic_tag tag_name={"h#{@level}"} class={card_title_class(@level)}>
        {@title}
      </.dynamic_tag>
      <p :if={@subtitle != []} class="mt-1 text-sm text-muted">{render_slot(@subtitle)}</p>
    </div>
    """
  end

  defp card_class, do: "block rounded-panel border border-hairline bg-surface"

  defp card_title_class(1), do: "text-[1.625rem] font-bold leading-8 tracking-tight text-ink"

  defp card_title_class(_level),
    do: "text-[0.8125rem] font-semibold uppercase tracking-[0.06em] text-muted"

  @doc """
  Renders a sidebar that slides in from the right, for details a page keeps out of
  the way. It starts closed; open it from any element with `show_sidebar/2`.

  While open, focus stays inside it. The close button, a click on the backdrop and
  Escape close it, and focus goes back to the element that opened it.

  ## Examples

      <.button phx-click={show_sidebar("client-details")} aria-controls="client-details">
        Details
      </.button>

      <.sidebar id="client-details" title="Details">...</.sidebar>
  """
  attr :id, :string, required: true
  attr :title, :string, required: true
  slot :inner_block, required: true

  def sidebar(assigns) do
    ~H"""
    <div id={@id} class="relative z-50 hidden">
      <div
        id={"#{@id}-backdrop"}
        class="fixed inset-0 bg-ink/20 backdrop-blur-[1px]"
        phx-click={hide_sidebar(@id)}
        aria-hidden="true"
      />
      <.focus_wrap
        id={"#{@id}-panel"}
        role="dialog"
        aria-modal="true"
        aria-labelledby={"#{@id}-title"}
        phx-keydown={hide_sidebar(@id)}
        phx-key="Escape"
        class="fixed inset-y-0 right-0 flex w-full max-w-md flex-col border-l border-hairline bg-surface shadow-xl"
      >
        <div id={"#{@id}-content"} class="flex min-h-0 flex-1 flex-col">
          <div class="flex items-center justify-between border-b border-hairline px-6 py-4">
            <h2 id={"#{@id}-title"} class="font-semibold text-ink">{@title}</h2>
            <button
              id={"#{@id}-close"}
              type="button"
              phx-click={hide_sidebar(@id)}
              class="rounded-field p-1.5 text-muted transition hover:bg-well hover:text-ink"
              aria-label={"Close #{String.downcase(@title)}"}
            >
              <.icon name="hero-x-mark" class="size-5" />
            </button>
          </div>
          <div class="flex-1 overflow-y-auto px-6 py-6 text-sm">{render_slot(@inner_block)}</div>
        </div>
      </.focus_wrap>
    </div>
    """
  end

  @doc """
  Renders a table with generic styling.

  ## Examples

      <.table id="users" rows={@users}>
        <:col :let={user} label="id">{user.id}</:col>
        <:col :let={user} label="username">{user.username}</:col>
      </.table>
  """
  attr :id, :string, required: true
  attr :rows, :list, required: true
  attr :row_id, :any, default: nil, doc: "the function for generating the row id"
  attr :row_click, :any, default: nil, doc: "the function for handling phx-click on each row"

  attr :row_item, :any,
    default: &Function.identity/1,
    doc: "the function for mapping each row before calling the :col and :action slots"

  slot :col, required: true do
    attr :label, :string
  end

  slot :action, doc: "the slot for showing user actions in the last table column"

  def table(assigns) do
    assigns =
      with %{rows: %Phoenix.LiveView.LiveStream{}} <- assigns do
        assign(assigns, row_id: assigns.row_id || fn {id, _item} -> id end)
      end

    ~H"""
    <table class="w-full text-sm tabular-nums [&_th]:text-left [&_th]:py-2 [&_th]:px-3 [&_th]:text-xs [&_th]:uppercase [&_th]:tracking-wider [&_th]:text-muted [&_td]:py-2.5 [&_td]:px-3 [&_tbody_tr:nth-child(even)]:bg-well/60">
      <thead>
        <tr>
          <th :for={col <- @col}>{col[:label]}</th>
          <th :if={@action != []}>
            <span class="sr-only">{gettext("Actions")}</span>
          </th>
        </tr>
      </thead>
      <tbody id={@id} phx-update={is_struct(@rows, Phoenix.LiveView.LiveStream) && "stream"}>
        <tr :for={row <- @rows} id={@row_id && @row_id.(row)}>
          <td
            :for={col <- @col}
            phx-click={@row_click && @row_click.(row)}
            class={@row_click && "hover:cursor-pointer"}
          >
            {render_slot(col, @row_item.(row))}
          </td>
          <td :if={@action != []} class="w-0 font-semibold">
            <div class="flex gap-4">
              <%= for action <- @action do %>
                {render_slot(action, @row_item.(row))}
              <% end %>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
    """
  end

  @doc """
  Renders a data list.

  ## Examples

      <.list>
        <:item title="Title">{@post.title}</:item>
        <:item title="Views">{@post.views}</:item>
      </.list>
  """
  slot :item, required: true do
    attr :title, :string, required: true
  end

  def list(assigns) do
    ~H"""
    <ul class="divide-y divide-hairline">
      <li :for={item <- @item} class="flex gap-4 py-3">
        <div class="flex-1">
          <div class="font-bold">{item.title}</div>
          <div>{render_slot(item)}</div>
        </div>
      </li>
    </ul>
    """
  end

  @doc """
  Renders a [Heroicon](https://heroicons.com).

  Heroicons come in three styles – outline, solid, and mini.
  By default, the outline style is used, but solid and mini may
  be applied by using the `-solid` and `-mini` suffix.

  You can customize the size and colors of the icons by setting
  width, height, and background color classes.

  Icons are extracted from the `deps/heroicons` directory and bundled within
  your compiled app.css by the plugin in `assets/vendor/heroicons.js`.

  ## Examples

      <.icon name="hero-x-mark" />
      <.icon name="hero-arrow-path" class="ml-1 size-3 motion-safe:animate-spin" />
  """
  attr :name, :string, required: true
  attr :class, :any, default: "size-4"

  def icon(%{name: "hero-" <> _} = assigns) do
    ~H"""
    <span class={[@name, @class]} />
    """
  end

  ## JS Commands

  def show(js \\ %JS{}, selector) do
    JS.show(js,
      to: selector,
      time: 300,
      transition:
        {"transition-all ease-out duration-300",
         "opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95",
         "opacity-100 translate-y-0 sm:scale-100"}
    )
  end

  def hide(js \\ %JS{}, selector) do
    JS.hide(js,
      to: selector,
      time: 200,
      transition:
        {"transition-all ease-in duration-200", "opacity-100 translate-y-0 sm:scale-100",
         "opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"}
    )
  end

  @doc """
  Opens the `<.sidebar>` with the given id: it slides in, the page behind stops
  scrolling, and focus moves into it. The element focused before is remembered, so
  `hide_sidebar/2` can give focus back.
  """
  def show_sidebar(js \\ %JS{}, id) when is_binary(id) do
    js
    |> JS.push_focus()
    |> JS.show(to: "##{id}")
    |> JS.show(
      to: "##{id}-backdrop",
      transition: {"transition-opacity ease-out duration-200", "opacity-0", "opacity-100"}
    )
    |> JS.show(
      to: "##{id}-panel",
      time: 200,
      transition:
        {"transition-transform ease-out duration-200", "translate-x-full", "translate-x-0"}
    )
    |> JS.add_class("overflow-hidden", to: "body")
    |> JS.focus_first(to: "##{id}-content")
  end

  @doc """
  Closes the `<.sidebar>` with the given id and gives focus back to the element that
  opened it.
  """
  def hide_sidebar(js \\ %JS{}, id) when is_binary(id) do
    js
    |> JS.hide(
      to: "##{id}-backdrop",
      transition: {"transition-opacity ease-in duration-150", "opacity-100", "opacity-0"}
    )
    |> JS.hide(
      to: "##{id}-panel",
      time: 150,
      transition:
        {"transition-transform ease-in duration-150", "translate-x-0", "translate-x-full"}
    )
    |> JS.hide(to: "##{id}", transition: {"duration-150", "", ""}, time: 150)
    |> JS.remove_class("overflow-hidden", to: "body")
    |> JS.pop_focus()
  end

  @doc """
  Translates an error message using gettext.
  """
  def translate_error({msg, opts}) do
    # When using gettext, we typically pass the strings we want
    # to translate as a static argument:
    #
    #     # Translate the number of files with plural rules
    #     dngettext("errors", "1 file", "%{count} files", count)
    #
    # However the error messages in our forms and APIs are generated
    # dynamically, so we need to translate them by calling Gettext
    # with our gettext backend as first argument. Translations are
    # available in the errors.po file (as we use the "errors" domain).
    if count = opts[:count] do
      Gettext.dngettext(PocketCfoV2Web.Gettext, "errors", msg, msg, count, opts)
    else
      Gettext.dgettext(PocketCfoV2Web.Gettext, "errors", msg, opts)
    end
  end

  @doc """
  Translates the errors for a field from a keyword list of errors.
  """
  def translate_errors(errors, field) when is_list(errors) do
    for {^field, {msg, opts}} <- errors, do: translate_error({msg, opts})
  end
end
