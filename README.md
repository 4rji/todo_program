# todo

An interactive terminal UI to discover, preview and run the scripts in
`/opt/4rji/bin/`. Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

## What it does

- Lists every script found in `/opt/4rji/bin/` (from `README.md`, `descriptions.json`
  and executable files in the directory).
- Fuzzy-ish search over names and descriptions, with a content-search mode that
  greps inside the script files.
- Detail view per script: short + detailed description, plus an image preview
  from `/opt/4rji/img-bin/{name}.{webp,png}` rendered inline with Kitty graphics or `chafa`.
- View the source of a script in a pager (`bat` if available, otherwise `less`/`cat`).
- Run the selected script; the command is copied to the clipboard first.
- A blue-gray light sweeps across a character-built Death Star during the
  1.8-second startup animation. The star fades away completely. The menu and
  search results appear at full contrast from their first frame.
- The animation runs at 30 FPS on interactive terminals of at least 66 columns
  by 32 rows and adapts to the terminal's background color. Resizing ends it
  immediately. Small terminals, redirected output and `TERM=dumb` skip it.
  The first 500 ms ignore input from the launch shortcut (such as Ctrl+T).
  After that, typing speeds up the remaining animation by 8× and carries
  through to the search. Ctrl+C exits immediately.

## Build & run

```sh
cd todo
go build -o todo     # build the binary
go run .             # run the interactive UI
go test ./...        # run tests
```

## Keybindings

| Key            | Action                                  |
| -------------- | --------------------------------------- |
| type / `/`     | start searching (name + description)    |
| `↑`/`↓`, `j`/`k` | move selection                        |
| `PgUp`/`PgDn`  | page up / down                          |
| `Enter`        | open detail view (then `Enter` to run)  |
| `Space`        | preview the script source in a pager    |
| `Esc`          | cancel search / leave detail view       |
| `Ctrl+C`       | quit                                    |

## Data sources

```
/opt/4rji/bin/
├── README.md            # script names + short descriptions (one per line)
├── descriptions.json    # optional detailed descriptions
├── .todoignore          # optional list of scripts to hide (one per line, # comments)
└── [executable scripts]

/opt/4rji/img-bin/
└── [name].{webp,png}    # optional preview images
```

## Optional external tools

Resolved at runtime with `exec.LookPath`; missing ones degrade gracefully.

- `kitten` — full-color bitmap previews in a direct Kitty terminal session.
- `chafa` — character-cell image previews in other terminals.
- `bat` — syntax-highlighted source preview (falls back to `less`/`cat`).
- `grep` — content-search mode.
- `pbcopy` (macOS) / `xclip` or `xsel` (Linux) — clipboard.
