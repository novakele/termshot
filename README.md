# termshot

[![License](https://img.shields.io/github/license/homeport/termshot.svg)](https://github.com/homeport/termshot/blob/main/LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/homeport/termshot)](https://goreportcard.com/report/github.com/homeport/termshot)
[![Tests](https://github.com/homeport/termshot/workflows/Tests/badge.svg)](https://github.com/homeport/termshot/actions?query=workflow%3A%22Tests%22)
[![Codecov](https://img.shields.io/codecov/c/github/homeport/termshot/main.svg)](https://codecov.io/gh/homeport/termshot)
[![Go Reference](https://pkg.go.dev/badge/github.com/homeport/termshot.svg)](https://pkg.go.dev/github.com/homeport/termshot)
[![Release](https://img.shields.io/github/release/homeport/termshot.svg)](https://github.com/homeport/termshot/releases/latest)

Generate beautiful screenshots of your terminal, from your terminal.

![termshot demo](.doc/demo.gif)

```sh
termshot lolcat -f <(figlet -f big termshot)
```

This command generates this screenshot:

![example](.doc/example-cmd-figlet.png)

## Highlights

**High-fidelity color.** `termshot` reads the ANSI escape codes your tools emit,
so colors and text decorations are reproduced faithfully — not re-highlighted.

![colored git graph](.doc/example-git-graph.png)

**Light and dark themes.** Switch the window chrome with [`--theme`](#--theme)
(`dark` by default, or `light`); your command's own colors are kept as-is.

![light theme](.doc/example-git-graph-light.png)

**Pipe any command straight in.** Just pipe output into `termshot` (see
[Piped input](#piped-input)); add [`--label`](#--label-l) to show the command
that produced it.

![piped input](.doc/example-dns.png)

Plus: [shrink the width to the content](#--fit-width-f) with `--fit-width`, store
your favorite flags in a [config file](#config-file), and run it on **Linux,
macOS and Windows**.

## Installation

To install with Homebrew on macOS or Linux:

```sh
brew install homeport/tap/termshot
```

### Download a pre-built binary

Every tagged release publishes statically-linked binaries for Linux, macOS and
Windows (amd64 and arm64) on the [Releases](https://github.com/novakele/termshot/releases/)
page. Each is available both as a standalone executable and as an archive.

The standalone executables use a stable, version-less name, so this URL always
grabs the latest Linux (x86-64) build:

```sh
curl -L -o termshot https://github.com/novakele/termshot/releases/latest/download/termshot_linux_amd64
chmod +x termshot
./termshot --version
```

Swap `linux_amd64` for `linux_arm64`, `darwin_amd64`, `darwin_arm64`, or
`windows_amd64.exe` as needed.

### Windows

On Windows, `termshot` runs the command in a pseudo console (ConPTY), which
requires Windows 10 (build 17763 / version 1809) or newer. Because Windows has
no terminal-resize signal, the pseudo console keeps the size it is created with.
Reading piped input (`somecmd | termshot`, or `--raw-read`) needs no pseudo
console and works everywhere.

### Clipboard support

Writing the screenshot to the clipboard with [`--clipboard`/`-b`](#--clipboard-b)
needs a helper on Linux/BSD, resolved from your `PATH`: install
[`wl-clipboard`](https://github.com/bugaevc/wl-clipboard) (`wl-copy`) for Wayland
or [`xclip`](https://github.com/astrand/xclip) for X11. It is optional — only
`--clipboard` uses it. macOS needs nothing extra.

## Usage

This tool reads the console output and renders an output image that resembles a user interface window. It's inspired by some other web-based tools like [carbon.now.sh](https://carbon.now.sh/), and [codekeep.io/screenshot](https://codekeep.io/screenshot). Unlike those tools, `termshot` does not blindly apply syntax highlighting to some provided text; instead it reads the ANSI escape codes ("rich text") logged by most command-line tools and uses it to generate a high-fidelity "screenshot" of your terminal output.

Like `time`, `watch`, or `perf`, just prefix the command you want to screenshot with `termshot`.

```sh
termshot ls -a
```

This will generate an image file in the current directory named after the
command and the current date and time, for example `ls_2026-12-21_09-04-05.png`.
Use `--filename`/`-f` to choose a different name (see below).

![basic termshot](.doc/example-cmd-ls-a.png)

In some cases, if your target command contains _pipes_—there may still be ambiguity, even with `--`. In these cases, wrap your command in double quotes.

```sh
termshot -- "ls -1 | grep go"
```

![termshot with pipes](.doc/example-cmd-ls-pipe-grep.png)

### Config file

Instead of passing the same flags on every run, you can store default values in
a YAML config file. Any value in the file is used only when the matching flag is
**not** given on the command line, so the precedence is:

```text
explicit command-line flag  >  config file  >  built-in default
```

By default `termshot` looks for the file at a per-user location:

| Platform | Default location |
|---|---|
| Linux   | `~/.config/termshot/config.yaml` |
| macOS   | `~/Library/Application Support/termshot/config.yaml` |
| Windows | `%AppData%\termshot\config.yaml` |

When the default config file does not exist yet, `termshot` creates it on the
next run as a commented template listing every key, so there is something to
edit. The keys mirror the flag names. Every available key, with its built-in
default shown as the value:

```yaml
columns: 0             # fixed column count (0 = automatic)
fit-width: false       # shrink width to the content when narrower than columns
margin: 48             # margin around the window
padding: 24            # padding inside the window
show-cmd: false        # include the command in the screenshot
no-decoration: false   # do not draw window decorations
no-shadow: false       # do not draw the window shadow
clip-canvas: false     # clip the canvas to the visible image area (no margin)
theme: dark            # color theme: dark or light
label: ""              # prepend a command/prompt line (useful with piped input)
filename: "{command}_%Y-%m-%d_%H-%M-%S.png"  # output filename (supports placeholders)
```

Every key is optional; omit the ones you do not want to change. A smaller,
practical example:

```yaml
columns: 120
fit-width: true
show-cmd: true
label: "$ "
filename: "{command}_%Y-%m-%d_%H-%M-%S.png"
```

The `filename` value supports [placeholders](#placeholders), so every capture is
named after the command and the current date and time without a shell wrapper.

Use `--config <path>` to load a specific file (it is an error if that file does
not exist), or `--no-config` to ignore any config file and fall back to the
built-in defaults. The `TERMSHOT_CONFIG` environment variable can also point at
a file, overriding the default location. Unknown keys are reported on standard
error and otherwise ignored.

### Flags to control the look

#### `--show-cmd`/`-c`

Include the target command in the screenshot.

```sh
termshot --show-cmd -- "ls -a"
```

![termshot that shows command](.doc/example-cmd-ls-a.png)

#### `--columns`/`-C`

Enforce that screenshot is wrapped after the provided number of columns. Use this flag to make sure that the screenshot does not exceed a certain horizontal length.

#### `--fit-width`/`-F`

Shrink the screenshot width to the actual content when it is narrower than `--columns`. By default, `--columns` renders the window at the full column width, which leaves empty space on the right when no line is that long. Combine `--fit-width` with `--columns` to keep the wrapping limit while trimming that trailing dead space. The flag has no effect without `--columns`, since an unbounded screenshot is already sized to its content.

```sh
termshot --columns 120 --fit-width -- "ls -a"
```

#### `--no-decoration`

Do not draw window decorations (minimize, maximize, and close button).

#### `--no-shadow`

Do not draw window shadow.

#### `--theme`

Select the color theme of the window: `dark` (default) or `light`.

```sh
termshot --theme light -- "ls -a"
```

Only the window chrome and the default (uncolored) text color change between
themes; the actual ANSI colors from the command output are rendered as-is.
Note that on a light background, colors chosen for a dark terminal may have
lower contrast.

#### `--margin`/`-m`

Add extra space (margin) around the window.

#### `--padding`/`-p`

Add extra space (padding) around the content inside the window.

#### `--clip-canvas`/`-s`

Clip the canvas to the visible image area, dropping the margin around the window. Useful when you want the window flush with the image edges.

### Flags for output related settings

#### `--clipboard`/`-b`

Do not create an output file with the screenshot, but save the screenshot image into the operating system clipboard. This overrules the `--filename` option.

Supported on macOS and on Linux/BSD. On Linux the image is placed on the clipboard with an external tool, resolved from your `PATH`:

- **Wayland** — [`wl-copy`](https://github.com/bugaevc/wl-clipboard) (package `wl-clipboard`)
- **X11** — [`xclip`](https://github.com/astrand/xclip)

termshot picks the tool that matches the running session (`WAYLAND_DISPLAY`/`DISPLAY`), falling back to whichever is installed. If neither is found it prints a message telling you which to install.

_Notes:_

- On X11, `xclip` serves the clipboard from a background process, so the image is lost if you close the terminal before pasting. `wl-copy` on Wayland keeps serving after the terminal closes.
- The screenshot is placed on the shared system clipboard; be mindful when the terminal output contains secrets.

#### `--filename`/`-f`

Specify a path where the screenshot should be generated. This can be an absolute path or a relative path; relative paths will be resolved relative to the current working directory. Defaults to `{command}_%Y-%m-%d_%H-%M-%S.png`, i.e. the command name followed by the date and time (see [placeholders](#placeholders)).

```sh
termshot -- "ls -a" # defaults to <cwd>/ls_<date>_<time>.png
termshot --filename my-image.png -- "ls -a"
termshot --filename screenshots/my-image.png -- "ls -a"
termshot --filename /Desktop/my-image.png -- "ls -a"
```

##### Placeholders

The filename may contain placeholders so the screenshot can name itself. This
is handy in a [config file](#config-file), where the same template is reused for
every capture:

| Placeholder | Expands to | Example |
| --- | --- | --- |
| `{command}` | the program being captured (base name of its first word); the first word of `--label` when there is no command, otherwise `termshot` | `git` |
| `{date}` | the date | `2026-12-18` |
| `{time}` | the time | `09-04-05` |
| `{datetime}` | `{date}_{time}` | `2026-12-18_09-04-05` |

In addition, `strftime`-style codes are expanded, so you can format the
timestamp exactly like `date +'...'` does (`%Y %y %m %d %H %I %M %S %p %a %A %b
%B %j %z %Z %s`, and `%%` for a literal `%`):

```sh
# both produce e.g. git_2026-12-18_09-04-05.png
termshot --filename '{command}_{datetime}.png' -- git status
termshot --filename '{command}_%Y-%m-%d_%H-%M-%S.png' -- git status
```

With piped input there is no command to read, so `{command}` uses the first word
of `--label` (and falls back to `termshot`):

```sh
dig +noall +answer example.com | termshot --label 'dig example.com' --filename '{command}_{datetime}.png'
# -> dig_2026-12-18_09-04-05.png
```

### Flags to control content

#### `--edit`/`-e`

Edit the output before generating the screenshot. This will open the rich text output in the editor configured in `$EDITOR`, using `vi` as a fallback. Use this flag to remove unwanted or sensitive output.

```sh
termshot --edit -- "ls -a"
```

#### Piped input

If you do not provide a command and standard input is not a terminal,
`termshot` reads the piped input and renders it directly—so you can pipe any
command's output straight into a screenshot:

```sh
dig +noall +answer reparationlanglois.com | termshot
```

This is equivalent to `--raw-read -`, so no pseudo terminal is created and the
`--show-cmd` and `--edit` flags have no effect. Because the output is piped,
`termshot` cannot know which command produced it; many tools also disable color
when their output is not a terminal, so pass the tool's own "force color" option
(or `CLICOLOR_FORCE=1`) if you want the colors preserved.

#### `--label`/`-l`

Prepend a command/prompt line to the screenshot. This is handy together with
piped input, to show the command that produced the output:

```sh
dig +noall +answer reparationlanglois.com | termshot --label "dig +noall +answer reparationlanglois.com"
```

### Miscellaneous flags

#### `--raw-write <file>`

Write command output as-is into the file that is specified as the flag argument. No screenshot is being created. The command-line flag `--filename` has no effect, when `--raw-write` is used.

#### `--raw-read <file>`

Read input from provided file instead of running a command. If this flag is being used, no pseudo terminal is being created to execute a command. The command-line flags `--show-cmd`, and `--edit` have no effect, when `--raw-read` is used.

#### `--version`/`-v`

Print the version of `termshot` installed.

```sh
$ termshot --version
termshot version 0.2.5
```

### Multiple commands

In order to work, `termshot` uses a pseudo terminal for the command to be executed. For advanced use cases, you can invoke a fully interactive shell, run several commands, and capture the entire output. The screenshot will be created once you terminate the shell.

```sh
termshot /bin/zsh
```

> _Please note:_ This project is work in progress. Although a lot of the ANSI sequences can be parsed, there are definitely commands in existence that create output that cannot be parsed correctly, yet. Also, commands that reset the cursor position are known to create issues.
