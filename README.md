# template

Blade templates for [BinX](https://github.com/binx-lang/compiler), written in BinX: emails, SMS and pages with variables, loops, conditions, layouts, components and escaping. The syntax is Laravel's Blade, so a Laravel developer reads and writes it without learning anything new; the engine is the same kind as Go's `html/template` or Rust's minijinja and tera: templates are read once, then rendered many times, and nothing in a template can run code or read files.

```sh
binx add github.com/binx-packages/template
```

```binx
import template

fn main() -> ! {
  let t = template.compile('Bonjour {{ $name }}, {{ $count }} {{ plural($count, "article") }} pour {{ $city | upper }}.')?
  print(template.render(t, {"name": "Léa", "count": "3", "city": "Laval"})?)
  // Bonjour Léa, 3 articles pour LAVAL.
}
```

What it does, in short:

- **Blade's syntax**: `{{ }}` escaped, `{!! !!}` raw, `{{-- --}}`, `@{{`, `@if`/`@elseif`/`@else`, `@unless`, `@isset`, `@empty`, `@foreach` with `$loop`, `@forelse`, `@for`, `@while`, `@break`/`@continue` (with a condition or a level), `@switch`, `@include` and its kin, `@each`, `@extends`/`@section`/`@yield`/`@parent`/`@show`, `@push`/`@stack`, components (`<x-alert>`, `@component`/`@slot`, `@props`, `$attributes`), `@json`, `@class`, `@style`, `@checked` and friends, `@verbatim`.
- **Expressions** read Blade's PHP (`$order->city`, `$order['city']`, `$a . $b`, `&&`, `!`) and plain names (`order.city`, `and`, `not`, `~`), with 80 safe functions that also work as filters (`$name | upper`) or methods (`$name->upper()`), and **your own functions**.
- **Three modes**: `html` escapes for HTML, `text` writes values as they are (plain-text emails), `sms` writes plain text an SMS can carry: tags out, characters outside GSM-7 replaced, spaces collapsed.
- **Data** is any BinX value (`template.render(t, order)`) or a [jsonvalue](https://github.com/binx-packages/jsonvalue) tree.
- **Failures** are `Invalid` with the template's name, line and column: `emails.welcome:2:13: there is no "nom" in this object`. A missing variable fails by default; `missing: "empty"` writes nothing instead.
- **Money and dates the Quebec way** by default: `1 234,56 $`, `jeudi 17 décembre`; `en-CA`, `en-US` and `fr-FR` too.
- **Every setting is an option**, and **every line of the package is run by its tests** (100% coverage).

## Contents

- [An email, start to end](#an-email-start-to-end)
- [Reading and rendering](#reading-and-rendering)
- [The engine and loaders](#the-engine-and-loaders)
- [Options](#options)
- [Echoes and comments](#echoes-and-comments)
- [Expressions](#expressions)
- [Conditions](#conditions)
- [Loops](#loops)
- [@switch](#switch)
- [Including templates](#including-templates)
- [Layouts: @extends and @section](#layouts-extends-and-section)
- [Stacks](#stacks)
- [Components](#components)
- [HTML attributes and @json](#html-attributes-and-json)
- [@set](#set)
- [Whitespace](#whitespace)
- [Functions](#functions)
- [Your own functions](#your-own-functions)
- [SMS](#sms)
- [Failures](#failures)
- [What is refused](#what-is-refused)
- [Compared with Blade, Go, minijinja and tera](#compared-with-blade-go-minijinja-and-tera)
- [Speed](#speed)
- [Choices made](#choices-made)
- [Testing](#testing)

Every example below was run; the comment after it, or the block after it, is what it printed.

## An email, start to end

`views/emails/shipped.blade.php`:

```blade
<p>Bonjour {{ $customer->name }},</p>
<p>Votre commande n° {{ $id }} est partie le {{ date($shipped_at, 'dddd D MMMM [à] HH[h]mm') }}.</p>
<ul>
@foreach ($lines as $line)
  <li>{{ $line->qty }} × {{ $line->item }} : {{ money($line->price * $line->qty) }}</li>
@endforeach
</ul>
@if ($note)
<x-alert type="info">{{ $note }}</x-alert>
@endif
<p>Total : {{ money($total) }}</p>
```

`views/components/alert.blade.php`:

```blade
@props(['type' => 'info'])
<div class="alert alert-{{ $type }}">{{ $slot }}</div>
```

`views/emails/shipped-sms.blade.php`:

```blade
Café Montréal : {{ $customer->name }}, votre commande n° {{ $id }} ({{ money($total) }}) est en route.
@if ($note)
Note : {{ $note }}
@endif
```

```binx
import template

type Customer {
  name: String
  city: String
}

type Line {
  item: String
  qty: Int
  price: Decimal
}

type Shipment {
  id: Int
  customer: Customer
  lines: List[Line]
  total: Decimal
  note: String
  shipped_at: String
}

fn main() -> ! {
  let order = Shipment(
    id: 1042,
    customer: Customer("Léa Tremblay", "Montréal"),
    lines: [Line("latte", 2, 5.25), Line("croissant aux amandes", 1, 4.75)],
    total: 17.59,
    note: "Livrer à la porte arrière",
    shipped_at: "2026-12-17T19:05:00Z",
  )

  // Once, at start: the options, where templates come from, and the ones to read now.
  let e = template.engine_with(template.Options(zone: "America/Montreal", trim_lines: true))?
    .with_loader(template.folder("views"))
    .load("emails.shipped")?
  print(e.render("emails.shipped", order)?)

  let sms = template.engine_with(template.Options(mode: "sms"))?
    .with_loader(template.folder("views"))
  let text = sms.render("emails.shipped-sms", order)?
  print(text)
  print("{template.sms_parts(text)} {template.is_gsm7(text)}")
}
```

```
<p>Bonjour Léa Tremblay,</p>
<p>Votre commande n° 1042 est partie le jeudi 17 décembre à 14h05.</p>
<ul>
  <li>2 × latte : 10,50 $</li>
  <li>1 × croissant aux amandes : 4,75 $</li>
</ul>
<div class="alert alert-info">Livrer à la porte arrière</div>

<p>Total : 17,59 $</p>

Café Montréal : Léa Tremblay, votre commande no 1042 (17,59 $) est en route.
Note : Livrer à la porte arrière
1 true
```

The price times the quantity is exact (`Decimal`), the date is shown in Montreal's time, and the SMS fits one message: `n°` became `no` because `°` isn't in the GSM-7 alphabet.

## Reading and rendering

| Function | What it does |
|---|---|
| `template.compile(source) -> Template!` | Reads a template with the default options. Invalid, with the line and column, when it isn't a valid template. |
| `template.compile_with(name, source, options) -> Template!` | The same with your options; `name` is used in failures. |
| `template.render(t, data: Json) -> String!` | Renders with `data`: a type of yours, a Map, anything that is a JSON object. |
| `template.render_value(t, data: jsonvalue.Value) -> String!` | The same with a jsonvalue tree (`jsonvalue.Null` for no data). |
| `template.render_string(source, data: Json) -> String!` | Reads and renders in one step. For templates used more than once, compile once. |

A `Template` keeps its `name`, `source`, `nodes` (the parsed tree), `layout`, `deps` (the templates it names with a fixed name) and the `options` it was read with; `render` uses those options. A template rendered this way has no other templates to include: use an engine for that.

The data's members become the variables: `{"name": "Léa"}` gives `$name`. Data that isn't an object fails with Invalid.

## The engine and loaders

An `Engine` holds templates by name, the loader for the others, your functions and the options. Build it once at start and keep it: each method gives a new Engine.

| Function or method | What it does |
|---|---|
| `template.engine() -> Engine` | Default options, no loader, no functions. |
| `template.engine_with(o) -> Engine!` | With these options (Invalid for a wrong one, NotFound for an unknown `zone`). |
| `e.with_options(o) -> Engine!` | The same on an existing engine. Set options before adding templates: delimiters are used when a template is read. |
| `e.with_loader(loader) -> Engine` | Where templates not added by hand come from. |
| `e.with_function(name, f) -> Engine` | A function templates can call (see [Your own functions](#your-own-functions)). Add functions before templates: names are checked when a template is read. |
| `e.add(name, source) -> Engine!` | Reads a template and keeps it, with every template it names that the loader has (its `@include`s, layout and components, recursively). |
| `e.load(name) -> Engine!` | Reads `name` through the loader, and what it names. |
| `e.get(name) -> Template!` | A kept template, or one read through the loader now. NotFound when there's none. |
| `e.compile(name, source) -> Template!` | Reads a template with the engine's options and functions without keeping it. |
| `e.render(name, data: Json) -> String!` | Renders a template by name. |
| `e.render_value(name, data) -> String!` | The same with a jsonvalue tree. |
| `e.render_template(t, data) -> String!` | Renders a template that isn't kept, with the engine's templates, functions and options. |

**Compile once, render many.** `add` and `load` read a template and everything it names with a fixed name (`@include('emails.lines')`, `@extends('layouts.mail')`, `<x-alert>`), so rendering touches no file. A name computed at render time (`@include($view)`) that the engine doesn't have is read through the loader on each render.

**Loaders** are `fn(String) -> String!`: they get a template's name and give its text, or fail.

| Loader | What it reads |
|---|---|
| `template.folder(dir)` | Files under `dir`, Blade's way: `emails.order` is `dir/emails/order.blade.php`, or `dir/emails/order.blade`. |
| `template.folder_with(dir, endings)` | The same, trying these endings in order: `[".txt", ".html"]`, or `[""]` for names with their ending. |
| `template.from_map(m)` | A `Map[String, String]` of name to text: tests, or templates kept in a database. |
| your own | Any `fn(name: String) -> String!`. Fail with NotFound when there's no such template: `@includeIf` and preloading skip those. |

The folder loaders refuse names that could leave the folder (`..`, a leading `/`, `.` or `~`, `\`, a NUL byte, empty parts) with Invalid, and give NotFound for a missing file or a folder. They don't follow the folder's symbolic links any differently from the system: keep links you don't trust out of the folder.

## Options

`template.Options(...)`, every field with a default:

| Option | Default | What it does |
|---|---|---|
| `mode` | `"html"` | `"html"` escapes `{{ }}` for HTML; `"text"` writes values as they are; `"sms"` writes them as they are, then turns the whole text into SMS-friendly plain text ([SMS](#sms)). |
| `missing` | `"error"` | A variable or key that isn't there: `"error"` fails the render with the place; `"empty"` writes nothing for it (it's null). |
| `max_depth` | `32` | Templates inside templates (`@include`, layouts, components) at most this deep: a template that includes itself stops here. |
| `max_loop` | `100000` | One loop (`@foreach`, `@for`, `@while`, `@each`, `range`) at most this many turns. |
| `max_output` | `10485760` | The rendered text at most this many bytes, checked in loops and at the end (`0`: no limit). |
| `trim_lines` | `false` | A directive alone on its line takes the whole line, indentation and line break included. Off, as in Blade, only the line break right after a directive goes ([Whitespace](#whitespace)). |
| `components` | `true` | Read `<x-name>` tags. Off, they're text. |
| `echo_open`, `echo_close` | `{{`, `}}` | The echo delimiters. Comments are these with `--` inside. |
| `raw_open`, `raw_close` | `{!!`, `!!}` | The raw echo delimiters. |
| `locale` | `"fr-CA"` | Numbers, money, dates and plurals: `"fr-CA"`, `"en-CA"`, `"en-US"`, `"fr-FR"`. |
| `decimal_mark`, `group_mark` | the locale's | `","` and `" "` in fr-CA, `"."` and `","` in English. |
| `money_format` | the locale's | `"%s $"` in fr-CA, `"$%s"` in en-CA and en-US, `"%s €"` in fr-FR; `%s` is the number. |
| `zone` | `""` | Dates with a time are shown in this zone (`"America/Montreal"`); `""` keeps the offset they were written with. |
| `date_format` | `"YYYY-MM-DD"` | The layout `date(x)` uses when none is given. |
| `sms_gsm7` | `true` | SMS mode: replace characters outside GSM-7 with close ones. |
| `sms_strip_tags` | `true` | SMS mode: remove HTML tags and turn entities back into characters. |

```binx
let o = template.Options(mode: "text", missing: "empty", locale: "en-CA", zone: "America/Montreal")
let t = template.compile_with("receipt", source, o)?
```

## Echoes and comments

```blade
{{ $name }}            escaped in html mode: <b> becomes &lt;b&gt;
{!! $html !!}          as it is
{{-- a note --}}       nothing
@{{ $name }}           the text {{ $name }} (for Vue or Alpine)
@@if                   the text @if
```

What a value writes, as PHP writes it: null and false write nothing, true writes `1`, numbers write their text (`19.90` stays `19.90`), text as it is. A list or an object fails: write `@json($x)`, `join($x, ", ")` or a loop. HTML escaping is Laravel's `e()`: `& < > " '` become `&amp; &lt; &gt; &quot; &#039;`.

An `@` right after a letter or digit starts no directive, so `info@example.com` stays text, as in Blade; a directive right after another one works (`@endif@endforeach`). `@` followed by a name that isn't a directive stays text (`@montreal`).

## Expressions

| Kind | Written |
|---|---|
| Variables | `$order` or `order` |
| Members | `$order->city`, `order.city`, `$order['city']`, `$lines[0]`, `lines.0`, `$lines[-1]` (from the end), `$order?->city` (null when `$order` is null or missing) |
| Literals | `'text'`, `"text"` (`\n`, `\t` in double quotes), `42`, `19.90`, `1e3`, `true`, `false`, `null` (any case), `[1, 2]`, `['city' => 'Laval']`, `['a', 'b' => true]` |
| Arithmetic | `+ - * / %`, unary `-` |
| Joining text | `$a . ' ' . $b` (PHP) or `$a ~ ' ' ~ $b` (Twig) |
| Comparison | `== != <> === !== < <= > >=`, `in`, `not in` |
| Logic | `&&`, `||`, `!` and `and`, `or`, `not` |
| Choices | `$a ?? 'default'`, `$a ?: 'default'`, `$ok ? 'oui' : 'non'` |
| Calls | `upper($x)`, `$x | upper`, `$x | truncate(20)`, `$x->upper()`, `Str::limit($x, 20)` |
| Constants | `JSON_PRETTY_PRINT`, `STR_PAD_LEFT`, `STR_PAD_RIGHT`, `STR_PAD_BOTH`, `PHP_EOL` |

```blade
{{ $customer->name . ' (' . $customer->city . ')' }}     Léa Tremblay (Montréal)
{{ $price * $qty }}                                      59.70
{{ 10 / 4 }} {{ 7 % 3 }}                                 2.5 1
{{ $order->note ?? 'aucune note' }}                      aucune note
{{ count($lines) > 1 ? 'articles' : 'article' }}         articles
{{ 'thé' in $tags }}                                     1
```

The rules, which follow PHP where Blade users expect them:

- **A dot is a member when it touches a name on both sides** (`order.city`); with a space, a quote or `$` after it, it joins text (`$a . $b`, `$a.' '`, `$a.$b`). Use `~` when in doubt.
- **Arithmetic is exact**: numbers with up to 18 digits are computed as `Decimal`s, so `19.90 * 3` is `59.70` and `0.1 + 0.2` is `0.3`; division keeps up to 10 decimals and drops trailing zeros (`10 / 4` is `2.5`, `1 / 3` is `0.3333333333`). Larger numbers use `Float`. Dividing by zero fails. Text that reads as a number counts as one (`"5" + 1` is 6), as do true (1), false and null (0).
- **Truth is PHP's**: null, false, 0, `""`, `"0"`, an empty list and an empty object are false.
- **`==` is PHP's loose comparison**: numbers by value (`1 == "1"`, `"10" == "1e1"`), null and booleans by truth (`null == false`, `0 == null`), the rest by content. `===` wants the same kind and value (`1 === 1.0` is true: JSON has one kind of number).
- **`<` and `>`** compare numbers by value and text byte by byte; other pairs fail.
- **`??`** gives the right side when the left is missing or null, without failing on a missing variable; so do `isset`, `empty`, `default` and `?->`.
- `and`, `or`, `&&`, `||` give true or false (as in PHP), not one of the values.
- `not` binds loosely (`not $a == $b` is `not ($a == $b)`, as in Jinja), `!` tightly (`!$a == $b` is `(!$a) == $b`, as in PHP).
- A filter binds to the value just before it: `$a ~ $b | upper` is `$a ~ ($b | upper)`.

## Conditions

```blade
@if ($order->total > 100) livraison gratuite @elseif ($order->total > 50) 5 $ @else 10 $ @endif
@unless ($paid) à payer @endunless
@isset($order->note) {{ $order->note }} @endisset
@empty($lines) aucun article @endempty
@hasSection('sidebar') ... @endif
@sectionMissing('sidebar') ... @endif
```

`@unless`, `@isset`, `@empty`, `@hasSection` and `@sectionMissing` take `@else` too. `@isset` takes several values: all must be there and not null.

## Loops

```blade
@foreach ($lines as $line)
  {{ $loop->iteration }}/{{ $loop->count }} {{ $line->item }}{{ $loop->last ? '.' : '' }}
@endforeach

@foreach ($prices as $name => $price) {{ $name }} : {{ money($price) }} @endforeach

@forelse ($lines as $line) {{ $line->item }} @empty Votre panier est vide. @endforelse

@for ($i = 0; $i < 3; $i++) {{ $i }} @endfor

@set($left = 3)
@while ($left > 0) {{ $left }} @set($left--) @endwhile
```

A list gives its items (and indexes 0, 1, ... as keys); an object gives its values (and member names as keys); null gives nothing. `$loop` has Blade's members: `index` (from 0), `iteration` (from 1), `remaining`, `count`, `first`, `last`, `even`, `odd` (by iteration), `depth` (1 for the outer loop) and `parent` (the outer loop's `$loop`, or null).

`@break` and `@continue` leave or skip a turn; `@break($i > 3)` and `@continue($line->qty == 0)` only when the condition holds; `@break(2)` and `@continue(2)` act on the loop two levels out, as PHP's `break 2`. In a `@switch`, `@break` ends the switch and `@continue` goes to the loop around it.

Every loop stops with Invalid past `max_loop` turns, so a `@while` that never ends can't hang a server.

## @switch

```blade
@switch($order->status)
  @case('paid') Payée @break
  @case('shipped')
  @case('delivered') En route ou livrée @break
  @default Inconnue
@endswitch
```

As PHP's switch: the first `@case` equal to the subject (`==`) or else `@default` starts, and the cases after it follow until a `@break`. Only whitespace may come between `@switch` and the first case.

## Including templates

```blade
@include('emails.lines')                          the included template sees every variable
@include('emails.lines', ['lines' => $order->lines])   plus these
@includeIf('emails.promo')                        nothing when there's no such template
@includeWhen($order->gift, 'emails.gift', ['to' => $order->to])
@includeUnless($order->paid, 'emails.unpaid')
@includeFirst(['emails.custom', 'emails.default'], ['x' => 1])
@each('emails.line', $lines, 'line', 'emails.no-lines')   once per item ($line and $key), or the last view when empty ('raw|text' writes text)
```

Names are given to the loader as written (`emails.lines`). An included template's `@set` doesn't change the includer's variables; its sections and stacks are shared.

## Layouts: @extends and @section

```blade
{{-- layouts/mail.blade.php --}}
<html><title>@yield('title', 'Café Montréal')</title>
@section('header')
<h1>Café Montréal</h1>
@show
<main>@yield('content')</main>
@stack('footer')
</html>
```

```blade
{{-- emails/order.blade.php --}}
@extends('layouts.mail')
@section('title', 'Commande ' . $order->id)
@section('header')
@parent
<p>Bonjour {{ $order->name }}</p>
@endsection
@section('content')
...
@endsection
```

Blade's rules: the child's sections are rendered first, then the layout with them. `@yield('name', 'default')` writes a section (the default is escaped). `@section ... @show` defines a section and writes it at once; a child's section replaces it, and `@parent` in the child's section stands for the layout's content. `@section('name', 'value')` is the short form (escaped). `@endsection` and `@stop` end a section; `@append` adds to one; `@overwrite` replaces one, `@parent` ignored. Layouts can extend layouts. Text in a child outside its sections isn't shown. `@extends` goes at the top level of a template, once.

## Stacks

```blade
@push('footer') <p>Merci</p> @endpush
@prepend('footer') <p>Café Montréal</p> @endprepend
@stack('footer')
```

A stack collects what children, included templates and components push before it's written.

## Components

Anonymous components, as Blade's: `<x-alert>` is the template `components.alert`, `<x-mail.button>` is `components.mail.button`.

```blade
{{-- components/button.blade.php --}}
@props(['primary' => false, 'href'])
<a href="{{ $href }}" {{ $attributes->merge(['class' => 'btn']) }}>{{ $slot }}@if ($primary) !@endif</a>
```

```blade
<x-button href="https://example.com/orders/{{ $order->id }}" :primary="true" class="big">Voir</x-button>
```

```html
<a href="https://example.com/orders/42" class="btn big">Voir !</a>
```

- **Attributes**: `type="error"` is text (with `{{ }}` inside), `:count="$n + 1"` is an expression, `disabled` alone is true, `::x-on="..."` keeps `:x-on` for Alpine.js. `user-name="..."` is `$userName` inside.
- **Inside**, a component sees only its attributes (as variables), `$slot` (the content between its tags, as HTML), its named slots and `$attributes`, not the variables of the page around it: as Blade's components.
- **Named slots**: `<x-slot:title>...</x-slot>` or `<x-slot name="title">...</x-slot>` give `$title`.
- **`@props(['type' => 'info', 'message'])`** gives defaults and takes those names out of `$attributes`.
- **`$attributes`** writes the remaining attributes (`id="a" disabled`); `$attributes->merge(['class' => 'btn'])` joins classes and adds defaults; `->only('id')`, `->except(['id'])`, `->get('id')`, `->has('id')`.
- `<x-alert />` closes itself; `<x-dynamic-component :component="$name" />` picks the component at render time.
- **`@component('components.alert', ['type' => 'error']) ... @slot('title') ... @endslot ... @endcomponent`**, Blade's older form, does the same with any template name. `@slot('footer', 'text')` is the short form.

## HTML attributes and @json

```blade
<p @class(['p-4', 'font-bold' => $active, 'hidden' => false])>      <p class="p-4 font-bold">
<p @style(['color: red', 'font-weight: bold' => $active])>          <p style="color: red; font-weight: bold;">
<input type="checkbox" @checked($subscribed) @disabled($locked)>    <input type="checkbox" checked >
<option @selected($city == 'Laval')>  @readonly(...)  @required(...)
<script>let order = @json($order);</script>
<script>let order = @json($order, JSON_PRETTY_PRINT);</script>
```

`@json` writes JSON safe inside `<script>`: `<`, `>`, `&` and `'` are written as `\u003c`, `\u003e`, `\u0026` and `\u0027`.

## @set

Not in Blade (which would use `@php`, refused here): `@set($total = 0)`, `@set($total += $line->qty, $count++)`, with `=`, `+=`, `-=`, `*=`, `/=`, `.=`, `~=`, `++` and `--`. It changes the variable where it lives (a loop's own variables are new each turn), or makes it in the innermost scope. It's what makes `@while` end.

## Whitespace

As in Blade, a directive takes the line break right after it, and nothing else: `@if ($x)⏎ text⏎ @endif⏎` writes ` text⏎` (with the spaces that were before `text`). Echoes and comments keep the line break after them.

With `trim_lines: true`, a directive or comment alone on its line takes the whole line (its indentation and its line break), as Jinja's `trim_blocks` and `lstrip_blocks` together. For plain-text emails, it's what you want:

```blade
<ul>
  @foreach ($items as $i)
  <li>{{ $i }}</li>
  @endforeach
</ul>
```

writes `<ul>`, one `  <li>...</li>` line per item, and `</ul>`, with no empty lines.

## Functions

Each works as a call (`upper($x)`), a filter (`$x | upper`, the value goes first) and a method (`$x->upper()`). Names after `/` are aliases (PHP's and Laravel's names, so Blade templates work as they are). Text functions count characters, not bytes. Upper and lower case cover ASCII and the Latin letters of French, Spanish, Portuguese and German (é, ç, ñ, ü, œ, ÿ).

**Text**

| Function | Gives |
|---|---|
| `upper(s)` / `strtoupper` / `mb_strtoupper` / `Str::upper` | `MONTRÉAL` |
| `lower(s)` / `strtolower` / `mb_strtolower` / `Str::lower` | `montréal` |
| `title(s)` / `Str::title` | `Rue Saint-Denis` (each word capitalized, the rest lowered; a word starts after a space, `-`, `/`, `(` or `"`) |
| `ucwords(s)` | each word capitalized, the rest as it is |
| `capitalize(s)` | `Hélène` from `hÉLÈNE` |
| `ucfirst(s)` / `Str::ucfirst`, `lcfirst(s)` / `Str::lcfirst` | the first character in upper or lower case |
| `trim(s, chars = " \t\n\r\0")`, `ltrim`, `rtrim` | without those characters at the ends |
| `length(x)` / `count` / `len` / `mb_strlen` / `sizeof` / `Str::length` | characters of text, items of a list or object, 0 for null |
| `strlen(s)` | bytes |
| `replace(s, from, to)`, `replace(s, ['a' => 'b', ...])` | replaced |
| `str_replace(search, replace, subject)` | PHP's, with lists too |
| `split(s, sep)`, `explode(sep, s)` | a list (`""` splits into characters) |
| `join(list, sep = "")`, `implode(sep, list)` | text |
| `truncate(s, n, end = "…")` | the first `n` characters then `end`, when longer |
| `limit(s, n, end = "...")` / `Str::limit` | the same, Laravel's ending |
| `words(s, n, end = "...")` / `Str::words` | the first `n` words |
| `wordcount(s)` / `str_word_count` | how many words |
| `wordwrap(s, width = 75, break = "\n")` | lines broken between words |
| `slug(s, sep = "-")` / `Str::slug` | `rue-saint-denis-montreal` |
| `urlencode(s)` / `url_encode` / `rawurlencode` | RFC 3986 percent-encoding (spaces as `%20`) |
| `repeat(s, n)` / `str_repeat` | `s` n times |
| `pad(s, n, with = " ", side = "right")` / `str_pad` | padded to `n` characters, on `"left"`, `"right"` or `"both"` |
| `contains(x, y)` / `str_contains` / `Str::contains` | text in text, an item in a list, a key in an object |
| `starts_with(s, p)` / `str_starts_with` / `Str::startsWith`, `ends_with` / `str_ends_with` / `Str::endsWith` | true or false |
| `plural(n, singular, plural = singular + "s")` / `pluralize` | singular for 0 and 1 in French (and -1 < n < 2), for 1 and -1 in English |
| `format(f, ...)` / `sprintf` | `%s` text, `%d` whole number, `%f` or `%.2f` with the locale's decimal mark, `%%` |

**Numbers, money and dates**

| Function | Gives (fr-CA) |
|---|---|
| `number(x, decimals = 0, dec = locale, group = locale)` / `number_format` | `1 234 568`, `number(1234.5, 2)` is `1 234,50`; `number_format($x, 2, '.', ',')` is `1,234.50`. Rounds half away from zero, as PHP. |
| `money(x, decimals = 2)` / `currency` | `1 234,56 $`; `-1 234,50 $`; en-CA `$1,234.56` |
| `percent(x, decimals = 0)` | `percent(0.155)` is `16 %` (`16%` in English) |
| `round(x, decimals = 0)`, `floor(x)`, `ceil(x)`, `abs(x)` | numbers (exact Decimals) |
| `min(list)` / `min(a, b, ...)`, `max` | the smallest or largest (null for an empty list) |
| `sum(list)`, `sum(list, 'price')` | the total, of a member when given |
| `date(x, layout = date_format)` / `format_date` | ISO text (`2026-12-17`, `2026-12-17T14:30:00Z`, `2026-12-17 14:30:00`) or a Unix timestamp in seconds, written with [Moment.js tokens](#date-layouts) |
| `now()` | this moment, as ISO text, in the `zone` |
| `filesize(n)` / `filesizeformat` | `1,5 kB`, `2,5 MB` (powers of 1000, as Jinja's) |

<a id="date-layouts"></a>Date layouts are BinX's `time` tokens (Moment.js, Day.js and Carbon's `isoFormat`): `YYYY` 2026, `MM` 12, `M` 12, `DD` 07, `D` 7, `HH` 09, `H` 9, `hh`/`h` 12-hour, `mm`, `ss`, `A`/`a` PM/pm, `Z` `-05:00`, `z` `EST`, `[text]` as written. `MMMM`, `MMM`, `dddd` and `ddd` are the locale's names: `jeudi 17 décembre`, `jeu. 17 déc.` in French; `Thursday 17 December`, `Thu 17 Dec` in English. With a `zone`, a date with a time is shown in it (`2026-12-17T14:30:00Z` is 09:30 in Montreal); a date alone (`2026-12-17`) is never moved. Text without an offset is read as UTC.

**Lists and objects**

| Function | Gives |
|---|---|
| `first(x)`, `last(x)` | the first or last item, member value or character |
| `reverse(x)` | a list backwards, or text character by character |
| `sort(list)`, `sort(list, 'price')` | in order (numbers by value, text byte by byte), stable |
| `unique(list)` | without repeats |
| `keys(x)` / `array_keys`, `values(x)` / `array_values` | an object's names or values; a list's indexes or items |
| `slice(x, start, length)` | part of a list or text; negative `start` counts from the end, negative `length` stops that far from the end |
| `pluck(list, 'customer.city')` / `map` | a member of each item (dotted paths) |
| `where(list, 'qty')`, `where(list, 'city', 'Laval')` | the items whose member is true, or equal (`==`) to the value |
| `chunk(list, n)` / `batch` / `array_chunk` | pieces of `n` items |
| `merge(a, b, ...)` / `array_merge` | lists one after the other, objects key by key (later wins); `$attributes->merge` |
| `only(obj, keys...)`, `except(obj, keys...)` | an object with or without those keys |
| `get(x, 'path.to.0', default)` / `data_get` | a member at a dotted path, or the default |
| `has(obj, key)`, `array_key_exists(key, obj)`, `in_array(needle, list)` | true or false |
| `range(n)` is 0 to n-1; `range(a, b, step = 1)` | from `a` to `b`, both included, as PHP's |

**Tests and conversions**

| Function | Gives |
|---|---|
| `isset(x, ...)` | every value is there and not null (never fails on a missing one) |
| `empty(x)` | missing, null, false, 0, `""`, `"0"`, empty list or object |
| `default(x, d)` | `d` when `x` is missing, null or `""` |
| `is_numeric`, `is_array` (lists and objects), `is_string`, `is_null` | true or false |
| `type(x)` / `gettype` | `null`, `boolean`, `number`, `string`, `array` or `object` |
| `string(x)` / `strval`, `int(x)` / `intval`, `float(x)` / `floatval`, `bool(x)` / `boolval` | converted (int truncates) |

**HTML**

| Function | Gives |
|---|---|
| `escape(s)` / `e` / `htmlspecialchars` | escaped HTML, marked safe (not escaped again) |
| `safe(s)` / `raw` | marked safe: `{{ safe($html) }}` writes it as it is |
| `nl2br(s)` | escaped (in html mode), with `<br />` before each line break, marked safe |
| `striptags(s)` / `strip_tags` | without HTML tags |
| `json(x, pretty = false)` / `json_encode` / `tojson` | JSON text |
| `template.escape_html(s)` (in BinX) | the same escaping as `{{ }}` |

## Your own functions

A function gets the values it's called with and gives one, or fails (the render fails with it):

```binx
import jsonvalue
import template

// tps(cents): the GST on an amount in cents.
fn tps(args: List[jsonvalue.Value]) -> jsonvalue.Value! {
  let cents = args[0].as_int() ?? 0
  jsonvalue.int(cents * 5 / 100)
}

fn main() -> ! {
  let e = template.engine().with_function("tps", tps).add("t", '{{ tps($cents) }} ¢ de TPS')?
  print(e.render("t", {"cents": 2000})?)          // 100 ¢ de TPS
}
```

They work as calls, filters (`$cents | tps`) and methods, and replace a built-in function of the same name. What they give is escaped in html mode; to give HTML, return `template.safe(html)` (and escape what came from users with `template.escape_html` first). A translation function (`__('messages.welcome')`), a route helper or a feature flag are a few lines each this way.

## SMS

`mode: "sms"` renders without escaping, then passes the text through `template.sms_text(text, options)`:

1. **HTML out** (`sms_strip_tags`): tags are removed; `<br>`, `</p>`, `</div>`, `</li>`, `</tr>`, `</h1>` to `</h6>`, `</table>`, `</ul>` and `</ol>` become line breaks; `&amp; &lt; &gt; &quot; &#039; &#39; &apos; &nbsp;` become characters. So one template can serve the email and the SMS.
2. **GSM-7** (`sms_gsm7`): characters outside the GSM-7 alphabet are replaced with close ones: `ê â î ô û ç ë ï ÿ` and the other accented letters lose their accent (GSM-7 keeps `é è à ù ì ò Ç Ä Ö Ñ Ü ä ö ñ ü`), `œ` is `oe`, `’ ‘` are `'`, `“ ” « »` are `"`, `– —` are `-`, `…` is `...`, `•` and `·` are `-`, `°` is `o`, `×` is `x`, `÷` is `/`, and non-breaking spaces are spaces. Anything else (an emoji) stays, and the message goes as UCS-2.
3. **Spaces**: tabs and runs of spaces become one space, each line is trimmed, at most one empty line in a row, nothing around the whole.

Why: one character outside GSM-7 turns the whole message into UCS-2, 70 characters instead of 160, so `crème brûlée « à emporter »` would cost two or three messages instead of one.

| Function | Gives |
|---|---|
| `template.sms_text(text, options)` | the steps above, for text from anywhere |
| `template.is_gsm7(text)` | whether the text goes as GSM-7 |
| `template.sms_parts(text)` | how many messages it takes: GSM-7 160 places (153 each when split; `^ { } \ [ ~ ] \| €` take two), UCS-2 70 UTF-16 units (67 each when split); 0 for `""` |

## Failures

Every failure is `Invalid`, except a template the loader doesn't have (`NotFound`). Its message starts with the template's name, line and column (in characters, from 1), and its fields hold them: `e.fields["template"]`, `["line"]`, `["column"]`.

```binx
template.compile_with("emails.welcome", "Bonjour\n" + '{{ $client->nom }', template.Options())
// emails.welcome:2:1: {{ is never closed with }}

template.render(t, {"client": {"name": "Léa"}})       // t is "Bonjour\n  {{ $client->nom }}"
// emails.welcome:2:13: there is no "nom" in this object
```

Read time catches unclosed tags and blocks (`@if is never closed: endif is missing`), stray ends (`@endif without the directive that opens it`), unknown functions and wrong numbers of values (`upper takes 1 values, not 2`), and bad expressions. Render time catches missing variables and members (unless `missing: "empty"`), wrong kinds (`@foreach needs a list or an object`, `can't write a list as text`), division by zero, and the limits.

## What is refused

A template can't run code or reach the system: `@php`, `@endphp`, `@inject`, `@use`, `@dd` and `@dump` fail when the template is read, and so do Laravel's directives that need a request or an app (`@csrf`, `@method`, `@auth`, `@guest`, `@can`, `@cannot`, `@env`, `@production`, `@vite`, `@livewire`, `@error`, `@session`, `@once`, `@fragment`, `@lang`, `@choice`, `@aware`, `@pushOnce`, `@pushIf`): add a function of yours for what they did. Functions are a fixed list plus yours; there are no method calls on values beyond those functions, no file access except through the loader, and no network. Loops, nesting and output have limits.

## Compared with Blade, Go, minijinja and tera

| | this package | Blade | Go text/template, html/template | minijinja | tera |
|---|---|---|---|---|---|
| Escaped and raw echo | `{{ }}`, `{!! !!}` | same | `{{ }}`; html/template escapes by context | `{{ }}`, `\|safe` | `{{ }}`, `\|safe` |
| Escaping by context (JS, CSS, URLs inside HTML) | no: HTML text only, `@json` for scripts | no | **yes** (html/template) | no | no |
| Conditions, loops, loop variable | yes, `$loop` | yes | `if`, `range`, `with`; no loop variable | yes, `loop` | yes, `loop` |
| `break` / `continue` | yes, with levels and conditions | yes | yes (Go 1.18) | `loop_controls` | yes |
| Includes, layouts, blocks | `@include`, `@extends`, `@section`, `@parent` | same | `template`, `block`, `define` | `include`, `extends`, `block`, `super()` | same |
| Components and slots | `<x-...>`, `@component`, `@props`, `$attributes` | same, plus class components | no | no | no |
| Macros | no (components instead) | no | `define` | yes | yes |
| Stacks (`@push`/`@stack`) | yes | yes | no | no | no |
| Assignments | `@set` | `@php` | `$x := ...`, `$x = ...` | `set`, `with` | `set`, `set_global` |
| Filters and functions | 80, with PHP/Laravel names, as calls, filters or methods | PHP | ~20 built-in | ~60 | ~50 |
| Your functions | yes | PHP | `Funcs` | yes | yes |
| Tests (`x is defined`) | functions (`isset`, `is_numeric`, ...) | PHP | no | yes | yes |
| Whitespace control | `trim_lines` | no | `{{-` and `-}}` | `trim_blocks`, `lstrip_blocks`, `{%-` | `{%-` |
| Missing variables | error or empty | error | `<no value>` or `missingkey=error` | lenient, strict or chained | error |
| Limits (depth, loops, output) | yes | no | no | fuel, recursion limit | no |
| Locale formatting (money, dates in French) | yes | Carbon, NumberFormatter | no | no | `date` filter, English |
| SMS plain text | yes | no | no | no | no |
| Runs code | never | `@php`, any PHP | methods on data | no | no |
| Line and column in errors | yes | PHP's line | yes | yes | yes |

What the others have and this package lacks:

- **Context-aware escaping** (Go's html/template): a value inside `<script>`, a `style` attribute or an `href` is escaped for that context. Here, `{{ }}` escapes for HTML text and attributes only; use `@json` inside scripts, and check URLs you didn't build.
- **Macros** (minijinja, tera) and Go's `define`: use components or `@include` with data.
- **Class-based components** (Blade): components here are anonymous (a template).
- **Whitespace control per tag** (`{{-`, `{%-` in Go, minijinja and tera): only the `trim_lines` option.
- **Tests with `is`** (`x is defined`, minijinja and tera): use the functions.
- **Filter blocks, `call` blocks, namespaces, loops over a filtered `if`** (minijinja, tera), **auto-reload of changed files** (minijinja's loader).
- **Laravel's directives tied to a request or an app** (`@csrf`, `@auth`, `@lang`, `@error`, `@once`, ...) and `@php`.
- **PHP's string interpolation** (`"Bonjour $name"` in a template string): join with `.` or `~`.
- **Upper and lower case** beyond Latin letters (Greek, Cyrillic, Turkish rules): the [text](https://github.com/binx-packages/text) package has them, as a function of yours.
- **Number formatting** in more locales than the four here.

## Speed

The same work in BinX and in Go 1.25's `html/template` and `text/template`, on an Apple M1: an order email of 20 lines with a loop, a condition, `$loop->even`, an upper-cased value and escaping (`bench/order.blade.php` and `bench/order.gotmpl`, data in `bench/order.json`). Each benchmark reads both files first (the template and the JSON data), as Go's does: "read only" is that part alone. `binx bench` runs `template_bench.bx`; `cd bench/go && go test -bench .` runs the Go side. The machine was shared with other work, so each number is the best of a few runs.

| Benchmark | BinX | BinX `--unchecked` | Go |
|---|---|---|---|
| read only (files and JSON) | 42.00 µs | 43.19 µs | 56.51 µs |
| read and compile | 66.49 µs | 63.99 µs | 74.95 µs (html/template), 67.78 µs (text/template) |
| read, compile, render 100 times, HTML | 4.95 ms | 4.89 ms | 4.78 ms (html/template) |
| read, compile, render 100 times, text | 4.04 ms | 3.98 ms | 2.00 ms (text/template) |

Rendering HTML costs the same as Go's html/template (about 49 µs a render, 2% more). Plain text takes twice as long as Go's text/template, which writes straight into one buffer; this package builds each block's text and joins it, and html/template's own escaping work evens that out. `--unchecked` gains 1 to 4%: the time goes into reference counting and maps, not into checks. Compiling is a little faster than html/template and about as fast as text/template.

## Choices made

The task left these open; here is what was chosen, and why.

- **Concatenation**: both PHP's `.` (with a space, quote or `$` after it) and Twig's `~`. `order.city` stays a member, as in Jinja, so both styles of variables work.
- **`$var` and `var`** are the same variable; `true`, `false` and `null` without `$` are literals.
- **Arithmetic in Decimal**, so money adds up; a division keeps 10 decimals.
- **Truth and `==` are PHP's**, as Blade's are (`"0"` is false), not Jinja's.
- **Missing variables fail by default** with the place, unlike PHP's warning, since a template silently missing a name in an email is worse than a failed send; `missing: "empty"` for the other way.
- **Whitespace as Blade's by default**, `trim_lines` for plain text.
- **French Quebec by default** for numbers, money, dates and plurals, the package's first users being in Montreal; the space between thousands is a plain space (not U+00A0) so text emails and SMS stay plain; set `group_mark` for another.
- **`range(a, b)` includes `b`** (PHP's), and `range(n)` is `0..n-1` (Jinja's, PHP has no one-argument form).
- **`@set`** exists because `@while` needs one and `@php` is refused.
- **Components are isolated** from the page's variables, as Blade's; includes see everything, as Blade's.
- **Attributes of a component are also variables** even without `@props`, so a quick component needs no declaration.
- **`@continue` inside `@switch`** goes to the enclosing loop (what PHP 7.3+ warns you meant).
- **`date()` reads text without an offset as UTC**, and never moves a date without a time.
- **SMS mode** strips tags, replaces non-GSM characters and collapses whitespace: the three things that make an email template work as an SMS and keep it at 160 characters.

## Testing

```sh
./test.sh             # binx test --coverage --min 100
binx bench            # template_bench.bx
cd bench/go && go test -bench .
```

The tests cover every directive, function, option and failure; `testdata/views` holds a small mail layout, an email, a partial and a component, read through `template.folder`.

## License

Apache-2.0. See [LICENSE](LICENSE).
