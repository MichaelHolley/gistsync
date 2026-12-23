# gistsync

Sync hand-picked single files — `.vimrc`, `.gitconfig`, a shell profile — between your
machines, using one secret GitHub Gist per file. Transfers are explicit: you say `push` or
`pull`, one file at a time, and the tool tells you when the two sides have diverged instead
of guessing.

**What it is not:** not a folder sync, not a background daemon, not a merge tool. It never
watches files, never syncs on its own, never merges, and never deletes a gist.

## Prerequisites

The [GitHub CLI](https://cli.github.com) is the only route to GitHub — gistsync holds no
token of its own. Install `gh`, then:

```bash
gh auth login
```

The `gist` scope is required.

## Install

Every install route requires the authenticated `gh` setup above.

### Prebuilt binary

Download the archive for your operating system and architecture from the
[latest release](https://github.com/MichaelHolley/gistsync/releases/latest), then extract it:

```bash
tar -xzf gistsync_*_darwin_arm64.tar.gz
```

Replace `darwin_arm64` with `darwin_amd64`, `linux_amd64`, or `linux_arm64` as needed.
Each archive includes `README.md` and `LICENSE`; `checksums.txt` on the release page covers
all four archives.

macOS may quarantine an unsigned downloaded binary. Clear the flag before installing it:

```bash
xattr -d com.apple.quarantine gistsync
```

Put the binary on your `PATH`:

```bash
sudo install gistsync /usr/local/bin/gistsync
```

### Go install

With Go 1.26.5 or newer:

```bash
go install github.com/MichaelHolley/gistsync@latest
```

### Build from source

With Go 1.26.5 or newer, from a source checkout:

```bash
go build -o gistsync .
```

Prebuilt Windows binaries are not offered yet, but the source is Windows-compatible and
can be cross-compiled:

```bash
GOOS=windows GOARCH=amd64 go build -o gistsync.exe .
```

Confirm the installed version with `gistsync version`; `gistsync --version` and
`gistsync -v` are equivalent.

If you use `go install .` instead, it lands in `$(go env GOBIN)` (default
`$(go env GOPATH)/bin`, usually `~/go/bin`). Make sure that directory is on your `PATH`, or
the `gistsync` command won't be found after install.

## First device

```bash
gistsync init
```

```bash
gistsync add ~/.vimrc
```

The logical name comes from the basename with leading dots stripped, so `~/.vimrc` is
tracked as `vimrc`. Pass `--name` to choose your own; you will need it if two files share a
basename.

```bash
gistsync push vimrc
```

That creates the secret gist and prints its URL. The gist's description is `gistsync:vimrc`
— that string, not the ID, is what the other machine looks for.

## Second device

The name is the bridge; the path differs on every machine, so you give it once to `link`.

```bash
gistsync init
```

```bash
gistsync list --remote
```

That shows every gistsync gist on your account and which are tracked here — useful when you
have forgotten what you named things.

```bash
gistsync link vimrc C:/Users/me/_vimrc
```

`link` finds the gist by its description, writes the `[[file]]` entry into this device's
`config.toml`, and records the gist ID. No gist ID is ever copied between machines by hand.
The path may point at a file that does not exist yet — that is the usual case.

```bash
gistsync pull vimrc
```

`pull` writes the file, creating parent directories if needed. `link` never touches your
files.

If the name is already in `config.toml`, the path is optional: `gistsync link vimrc` just
records the gist ID.

### When the file is already there

`link` compares the two copies and tells you where you stand:

- **identical** — it records the sync markers and you are `clean` immediately, no transfer.
- **different** — it links anyway and prints both locations. Nothing has been overwritten,
  and the state is `conflict`: the two copies have no version in common, so `push` and
  `pull` both refuse until you pick a winner with `--force`. `gistsync diff vimrc` shows
  what differs.

## Everyday use

```bash
gistsync status
```

| state             | meaning                                            | what to do        |
|-------------------|----------------------------------------------------|-------------------|
| `clean`           | both sides match the last sync                     | nothing           |
| `ahead`           | you edited locally                                 | `push`            |
| `behind`          | the other machine pushed                           | `pull`            |
| `conflict`        | both changed since the last sync, or the two copies never shared one | `diff`, then force one way |
| `never pushed`    | no gist yet for this name                          | `push` or `link`  |
| `missing locally` | the configured path does not exist                 | `pull`            |

The state column is colour-coded when stdout is a terminal — green `clean`, yellow `ahead`,
cyan `behind`, red `conflict`/`missing locally`, magenta `never pushed`. Set `NO_COLOR` or pipe
the output to get plain text.

Offline, `status` still works: it prints `remote unknown` per file and tells you whether the
local copy changed. `diff`, `push`, `pull`, `link`, and `add` need the network and fail loudly
without it, changing nothing.

To see what differs between the local file and its gist:

```bash
gistsync diff vimrc
```

Lines marked `-` are only in the local file, lines marked `+` only in the gist. Differences in
line endings (CRLF or LF) or the trailing newline are reported in a sentence below the lines.
Control characters are shown as symbols, such as `␛` for escape. `diff` changes nothing on
either side, needs no external diff tool, and exits 0 whether or not the sides differ.

`push` refuses when you are `behind` or in `conflict`; `pull` refuses when you are `ahead` or
in `conflict`. There is no merge — you pick a winner:

```bash
gistsync push --force vimrc
```

```bash
gistsync pull --force vimrc
```

The first overwrites the gist with the local file, the second overwrites the local file with
the gist. Run `gistsync diff vimrc` before you run either.

On a terminal, `push` and `pull` ask instead of refusing: they show the same explanation and
let you confirm the overwrite or cancel.

To stop tracking a file here:

```bash
gistsync rm vimrc
```

That untracks it locally and leaves both the file on disk and the gist on GitHub alone —
delete the gist yourself on github.com if you want it gone.

## Interactive prompts

When both stdin and stdout are a terminal, gistsync fills in what you leave out:

- `diff`, `push`, `pull`, and `rm` without a name let you pick from the tracked files.
- `add` without a path asks for one, and asks for a name when the derived one is taken.
- `link` without a name lets you pick from the gistsync gists not tracked here, then asks
  where the file should live.

Network calls show a spinner on stderr. Pipes, redirects, and scripts never see a prompt —
missing arguments are an error there, exactly as before.

## Where things live

Both files sit in `~/.gistsync/` (`%USERPROFILE%\.gistsync\` on Windows):

- **`config.toml`** — one `[[file]]` block per tracked file, with the name and this
  machine's absolute path. `add` and `link` write it for you; editing it by hand is
  supported but never required.
- **`state.json`** — the tool's. Gist IDs and last-sync fingerprints, per device. Editing it
  by hand is how you get a wrong answer from `status`.

Content moves byte-exact in both directions: CRLF stays CRLF, a missing trailing newline
stays missing. Text only — binary and non-UTF-8 files are refused rather than mangled.

## Releasing

Push a semantic version tag to create a GitHub Release automatically:

```bash
git tag v0.1.0
git push origin v0.1.0
```

The release workflow builds static macOS and Linux binaries for amd64 and arm64, packages
the documentation and license, publishes checksums, and groups generated notes by
Conventional Commits prefix. It uses only the repository's built-in workflow token.

After the first release, verify both distribution paths with a downloaded binary and with
`go install github.com/MichaelHolley/gistsync@latest`, then run `gistsync version`.

Adding prebuilt Windows support later requires adding `windows` to the GoReleaser target
matrix, selecting zip archives for Windows, and documenting and testing SmartScreen, ANSI
output, and file-replacement behavior on Windows itself.
