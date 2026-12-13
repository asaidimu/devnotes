---
name: devnotes
description: Use the devnotes CLI to read, query, and manage DevNotes — structured @note comments embedded directly in source code (todos, issues, observations, decisions). Trigger this whenever the user's repo contains @note comments or a .devnotes/index.json file, when they ask to find/list/triage todos or issues "in the code" rather than in a separate tracker, when they ask you to leave a note/flag a bug/mark something resolved/assign a note while reading or writing code, or when they mention devnotes, note IDs (#some-id), or want a project-management view (backlog, report, who's assigned what) derived from source comments. Also trigger when writing a @note comment by hand (not via the CLI), since directives only count at column 0 and the header spacing is strict. Always prefer the devnotes CLI (`check`, `index`, `list`) over grepping for `@note`; an index is optional for `check` and for note mutations.
---

# devnotes

devnotes is project-management state (todos, issues, decisions, assignments)
living directly in source code as structured comments, plus a CLI that
validates, indexes, queries, and mutates them. Use it instead of grepping for
`TODO`/`FIXME` or hand-editing comments whenever the repo has it available.

## The one idea that explains everything

**The comment in the source file is the record of truth. Everything else is
derived.**

- `.devnotes/index.json` is a disposable cache built by scanning source.
  Delete it, run `devnotes index init`, get it back — no data loss.
- Every command that *changes* a note (`note add`, `note claim`, `note
  resolve`, `note status`, `note priority`) edits the actual comment in the
  host file (or the bare text in a `.dn`/`.devnotes` file), then re-syncs
  just that file into the index *when an index exists*. Mutations work
  without an index; the source comment is still updated.
- Every command that *reads* (`list`, `show`, `trace`, `report`) reads only
  the index — fast, no re-parsing, but can go stale if files changed outside
  devnotes. Run `devnotes index status` if results look wrong; `devnotes
  index update` to re-sync.

If you ever need to choose between editing the index file directly or using a
`devnotes note ...` command: always use the command. Hand-editing the index
does not touch the source comment, so the two will diverge.

## Notes grammar

A note is a comment block with a header, then any mix of directive lines and
body lines:

```
header_line
(directive_line / body_line)*
```

- `directive_line` starts at column 0 after any host-comment prefix is
  stripped: `@status`, `@priority`, `@tags`, `@created`, `@author`, `@see`,
  or a custom `@name`.
- `body_line` is everything else. Whitespace left between the comment marker
  and `@` is ignored, so `//        @status open` and ` *   @status open` are
  directives. In a bare `.dn` / `.devnotes` file (no comment marker), an
  indented `  @status open` is body text.
- There is no mandatory blank separator. Blank lines are ordinary body text;
  a leading blank line after the header/directives is treated as a visual
  separator and is not included in the indexed body. Formatters may insert
  one for readability.
- A header such as `@note #id category : Title` always starts a new note. To
  write literal directive-looking text, escape the `@` (`\@note`,
  `\@status open`).
- `@see` is the one directive-like form allowed inline in note text (title or
  body).

### Header line

```
@note #<id> <category> : <title>
```

- `#<id>` — `#` followed by letters/digits/`_`/`-`. Referenced elsewhere with
  or without the leading `#`; devnotes CLI commands accept both forms.
- `<category>` — `observation`, `todo`, `issue`, `context`, `lesson`,
  `prompt`, or any custom identifier (custom categories parse fine but get an
  `info`-level `UNKNOWN_CATEGORY` diagnostic from `devnotes check`; the CLI
  does not read the LSP's `devnotes.toml` category list).
- `: <title>` — **the first colon after the category, with whitespace on
  both sides (canonically ` : `), starts the title.** Everything after the
  whitespace following that colon, including further colons, is title text:
  ```
  @note #x observation : Why A : B is necessary
  ```
  title is `Why A : B is necessary`, not `Why A`. `@note #x todo:Title` is
  invalid: whitespace is required on both sides of the colon. An empty title
  is a `MISSING_TITLE` error (often alongside `INVALID_HEADER`).

The header carries identity and category only. Status, priority, timestamps,
tags, authors, and references are **column-0 directive lines**, one value per
line. They may appear anywhere after the header, even between or after body
lines:

```
@status open                    # open | resolved | wontfix | deprecated
@priority high                  # critical | high | medium | low
@tags #pooling #memory          # space- or comma-separated
@created 2026-08-20             # ISO 8601; @timestamp is an alias
@author jane
@see #other-id                  # or a bare URL
@name value                     # custom directive
```

- Status defaults to `open` when omitted.
- Canonical priorities are `critical` (P0), `high` (P1), `medium` (P2), and
  `low` (P3). The legacy aliases `P0`–`P3` are accepted in `@priority` for
  migration, but tools emit the words. Priority is optional.
- Repeating a core directive (`@status`, `@priority`, `@tags`, `@created`)
  is a `DUPLICATE_FIELD` error.
- Directive order is not enforced. The LSP formatter emits `@status`,
  `@priority`, `@tags`, `@created`, then authors/references. There is no
  `devnotes format` CLI command — `note add`/`note *` preserve the layout
  they edit, and `migrate` only rewrites legacy headers and `=` spellings.
- Some generators write `=` instead of a space (`@status=open`,
  `@tags=#a,#b`). That parses as if it were the canonical space form;
  `devnotes migrate` rewrites the known `=` directives to canonical
  `@status open` form. You do not need to rewrite them by hand.
- Old positional headers (`@note #id issue P1 #tag : Title`) are legacy. The
  current grammar reports them as parse errors, but the index still recovers
  their metadata; `devnotes migrate` rewrites them to the directive form.

### Directive lines and inline `@see`

```
@see #other-id        (or a bare URL)
@author name
@name value            (custom directive — preserved, flagged UNKNOWN_DIRECTIVE at info level)
```

A directive is recognized when `@name` is the first non-whitespace character
of a normalized line; whitespace left after the host comment prefix is
ignored. In a bare `.dn` file with no comment marker, leading indentation
still makes a directive-looking line body text. A `@see` directive line
consumes the rest of the line as its target, so keep that target to a single
`#id`, URL, or quoted value or `trace` will treat the whole line as one
target:

```
See @see #other-id and @see https://example.com/design for context.
See @see "design doc, revision 2" for the quoted form.
```

Inline targets are a single token: a `#id`, a `scheme:...` URL, a
double-quoted value (which may contain spaces), or any other bare token.
Sentence punctuation after an inline target is trimmed. Only targets whose
value starts with `#` are followed by `devnotes trace <id>`; URLs and other
non-ID text are recorded but not walked. An escaped `\@see #id` is literal
body text. `trace` follows both directive and inline `@see #id` references.

### Diagnostics (`devnotes check`)

| Code | Severity | Meaning |
|---|---|---|
| `INVALID_HEADER` | error | the region doesn't parse as a note (bad header spacing, stray text in a `.dn` file, etc.) |
| `INVALID_ID` | error | note ID is malformed (must be `#` + letters/digits/`-`/`_`) |
| `MISSING_TITLE` | error | title is empty after the delimiter |
| `INVALID_STATUS` | error | `@status` value isn't one of the four valid values |
| `INVALID_PRIORITY` | error | `@priority` value isn't a canonical word or `P0`–`P3` alias |
| `INVALID_TIMESTAMP` | error | `@created`/`@timestamp` value isn't a valid ISO 8601/calendar date |
| `INVALID_TAG` | error | tag has invalid characters or is repeated within one note |
| `DUPLICATE_FIELD` | error | same core directive (status/priority/tags/created) given twice |
| `DUPLICATE_ID` | warning | same `#id` used by more than one note in the workspace |
| `UNRESOLVED_REFERENCE` | warning | `@see #id` points at an ID that doesn't exist anywhere |
| `INVALID_DIRECTIVE` | warning | extension directive name is malformed (e.g. starts with a digit) |
| `UNKNOWN_CATEGORY` | info | category isn't one of the built-in set |
| `UNKNOWN_DIRECTIVE` | info | a custom `@name value` directive (e.g. `@assignee`) — expected and harmless |

`devnotes check` re-parses source and does not require an index. It exits
non-zero only when at least one **error**-severity diagnostic exists;
warnings and info do not fail the command. That means `DUPLICATE_ID` and
`UNRESOLVED_REFERENCE` are reported but do not fail CI on their own.

Note what's *not* in this table: there is no separate code for a
directive-looking line that is indented in a bare `.dn` file; there it is
ordinary body text and `check` stays silent. In host comments, padding after
the comment marker does not stop a directive from being recognized, so
`//   @status open` is validated like a column-0 directive. A well-formed but
unsupported `@name` is reported as `UNKNOWN_DIRECTIVE` (info); a malformed
name is `INVALID_DIRECTIVE` (warning).

## Setup

```
devnotes index init          # first time in a repo, or after cloning
devnotes index status        # is the index stale vs. the working tree?
devnotes index update        # re-sync (whole repo, or pass specific paths)
```

Global flags on every command: `--root <dir>` (default `.`), `--index <path>`
(default `.devnotes/index.json`), `--json` (machine-readable output instead
of text — use this when you're going to parse the result programmatically
rather than show it to the user).

If a command says "loading index... run `devnotes index init` first", that's
literal — do that, then retry.

### What gets scanned

- Standalone DevNotes files: `.dn` and `.devnotes`. The whole file is
  DevNotes; there is no comment prefix. Stray non-note text is reported as
  `INVALID_HEADER`.
- Host files: `.go`, `.ts`/`.tsx`, and `.js`/`.jsx`/`.mjs`/`.cjs`. A comment
  region is only parsed as DevNotes if it contains a `@note ` header;
  ordinary comments are ignored. Text before the first header in that region
  is ignored too.
- `note add` writes `// `-prefixed comments for host files and bare lines for
  `.dn`/`.devnotes`, copying the indentation of the anchor line. It does not
  check the extension: adding a note to an unsupported file succeeds, but
  `check`/`index` will never see it.
- `check`/`index` directory scans skip hidden directories (including `.git`
  and `.devnotes`) and `node_modules`.

## Reading the backlog

```
devnotes list                                   # everything
devnotes list --category=todo --status=open
devnotes list --priority=critical --assignee=alice
devnotes list --group-by=status                 # or category|priority|assignee
devnotes show <id>                              # full detail: body, refs, extensions, location
devnotes trace <id> --direction=out             # what this note references
devnotes trace <id> --direction=in              # what references this note
devnotes trace <id> --direction=both --depth=3
devnotes report --by=priority                   # counts, for a PM-style overview
```

Defaults: `list` returns everything; `trace` defaults to `--direction=out`
and `--depth=2`; `report` defaults to `--by=category`. `--group-by` only
affects text output — with `--json`, `list` returns a flat array.

`trace` follows references whose recorded value starts with `#`. Bare-URL
`@see` targets, quoted non-ID text, and other bare tokens have nothing to walk
to, so they are skipped in the graph. A column-0 `@see #id extra words` line
records the single target `#id extra words`, so `trace` tries to follow that
and usually reports a dangling reference; keep the target to one `#id`.
Inline `@see #id` references in body text are indexed too. In host comments an
indented `@see #id` line is still a directive (padding after the marker is
ignored); in a bare `.dn` file an indented one is body text, but the inline
form still applies, so it is followed as a reference.

Prefer `list`/`report` over re-grepping the codebase for `@note`: the index
is already built, filtering is instant, and you get structured fields
(status, priority, assignee) instead of raw text you'd have to re-parse.

## Capturing and updating notes

```
devnotes note add <file> --category=todo --title="..." \
  [--line=N] [--priority=high] [--status=open] [--tags=a,b] \
  [--timestamp=2026-08-20] [--body="..."] [--author=name] \
  [--see=#other-id,...] [--id=custom-id]
```

- `--line` is 1-based, and means "insert *before* this line." Omit it to
  append at end of file. The inserted block copies the indentation of the
  anchor line (or the previous line at EOF).
- Category and title are the only required flags.
- If you don't pass `--id`, one is generated from the title with a short
  random suffix (`fix-pool-leak-1a2b3c4d`).
- `--timestamp` is emitted as an `@created` directive. `--priority` accepts
  canonical words or `P0`–`P3` and writes the canonical word.
- `--status=open` is the default and is omitted from the generated note; any
  other status is written as an `@status` directive.
- `note add` only enforces that category and title are non-empty. It does not
  validate status, priority, or a custom `--id`; a bad value is written to
  source and reported by `devnotes check`. Run `check` after scripted adds.
- A blank line may be inserted before `--body` for readability; it is not
  syntactically required.

```
devnotes note claim <id> --assignee=name       # writes @assignee into source
devnotes note resolve <id> [--body="closing note"]
devnotes note status <id> <open|resolved|wontfix|deprecated>
devnotes note priority <id> <critical|high|medium|low>   # P0-P3 also accepted
```

All four mutation commands look up which file the note lives in via the
index first. If the index is missing or doesn't contain the ID, they fall
back to scanning `--root` for it, so they work without an index (slower).
Pass `--file <path>` to skip lookup, or when a stale index points at the
wrong file. `note claim` writes `@assignee` (an extension directive, so
`check` reports it as `UNKNOWN_DIRECTIVE` at info level); it does not change
the note's status.

## Matching the command to the situation

**Reading code and want to flag something without breaking flow** (a
reviewer spotting a bug, an experimenter noting an observation): `devnotes
note add <file> --line=<N> --category=issue --title="..."` right at the line
in question. Low ceremony — category and title are the only things you must
decide.

**Picking up work** (a todo or issue assigned to you, or that you're about
to fix): `devnotes list --category=todo --status=open` to find it, `devnotes
show <id>` for full context, `devnotes trace <id>` to pull in anything it
references before touching the code, `devnotes note claim <id>
--assignee=you` to mark it, then `devnotes note resolve <id> --body="..."`
when done.

**Flagging problems from CI/QA**: `devnotes note add` with every flag
supplied (no interactive prompts, so it's script-safe), then `devnotes check
.` as the actual gate — `check` is the validation command (diagnostics table
above), separate from indexing. It exits non-zero only for error-severity
diagnostics, so a CI job typically runs both: `check` to fail the build on
malformed notes, and `list --status=open --priority=critical --json` to fail
the build on unresolved criticals.

**Getting a PM-style view**: `devnotes report --by=status` or `--by=assignee`
for counts; `devnotes list --group-by=category` for a scannable backlog.
`note claim` is the assignment mechanism — there's no separate "assign"
concept, claiming a note *is* assigning it (it does not change status).

## Other gotchas worth knowing

- **IDs**: the engine's internal representation includes the `#`
  (`#pool-owner`), but every CLI flag/arg accepts the ID with or without it.
  Don't worry about which form to use.
- **`note add` with no `--line`** appends at the literal end of the file with
  no blank-line separation from whatever precedes it. Valid, just a little
  visually rough — pass `--line` if you want it placed precisely.
- **Mutations do not create an index.** If you run `note add` (or another
  mutation) without ever running `index init`, the source comment is updated
  but `list`/`show`/`trace`/`report` cannot see it until you index the repo.
- **Stale index**: `list`/`show`/`trace`/`report` never re-scan source
  automatically. If someone hand-edited a note comment outside devnotes (or
  you're looking at a repo you just pulled), run `devnotes index update`
  first, or you'll be querying stale data.
- **`check` vs. the index are independent.** `check` re-parses fresh from
  source every time and never touches `.devnotes/index.json`. It's the
  thing to run in CI; it does not require an index to exist.

## Command reference (quick lookup)

| Command | Reads/writes | Purpose |
|---|---|---|
| `check [paths...]` | source only | diagnostics (see table above); non-zero exit only on errors |
| `migrate [paths...]` | writes source | rewrite legacy positional headers and known `@name=value` directives (`--dry-run` to preview) |
| `index init` | writes index | full workspace scan |
| `index update [paths...]` | source → index | incremental re-sync, hash-diffed |
| `index status` | reads both | stale/missing/untracked files |
| `note add <file>` | writes source, then index if present | capture a new note |
| `note claim <id>` | writes source, then index if present | set `@assignee` |
| `note resolve <id>` | writes source, then index if present | status → resolved, optional closing body |
| `note status <id> <status>` | writes source, then index if present | any lifecycle transition |
| `note priority <id> <critical|high|medium|low>` | writes source, then index if present | reprioritize (`P0`-`P3` accepted) |
| `list` | reads index | filtered listing |
| `show <id>` | reads index | full detail on one note |
| `trace <id>` | reads index | walk the `@see` graph |
| `report` | reads index | counts by category/status/priority/assignee |

Every command supports `--help` for the exact current flag set if this
reference and the binary ever drift.
