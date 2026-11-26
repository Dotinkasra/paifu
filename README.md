# paifu

Standalone Mahjong Soul JP and Riichi City replay downloader and offline
converter for MJAI and Tenhou editor JSON. The default
credential file is `$XDG_CONFIG_HOME/paifu/auth.json` (falling back to
`~/.config/paifu/auth.json`). It has one entry per provider under `sites`.

Use `paifu init` to generate the full template (mode 0600). Fill in the
providers you use. `paifu migrate` merges legacy flat Mahjong Soul credentials
and the default sibling `riichi-city.json` into `auth.json`. It leaves the
old Riichi City file in place and is safe to rerun on a unified config.
Explicitly selected legacy flat files are also readable.

Pass `--config FILE` before the command to select a different config.
Sessions are private and keyed by provider, canonical config path, and
credential identity. Symlinks to the same file share a session. Changing one
provider's credentials invalidates that provider's session.
`PAIFU_CONFIG_DIR` and `PAIFU_STATE_DIR` override the default directories.
The Epsilon workspace wrapper and Reviewer use `.local/paifu` and
`.local/paifu/state`.

Run from the Epsilon workspace:

    ./paifu doctor
    ./paifu auth
    ./paifu auth check
    ./paifu fetch 'https://game.mahjongsoul.com/?paipu=…' --output ./records
    ./paifu fetch --output - 'https://game.mahjongsoul.com/?paipu=…'

`./paifu auth check` checks all configured sites. Pass `--site SITE` before
`auth check` to check only that site. Empty entries are skipped in an all-site
check. A failed check is reported without stopping the other checks.

The last command writes MJAI JSON Lines to stdout. Diagnostics use stderr.
Use `auth` to update the selected credential file.
The global --timeout flag takes seconds and precedes the subcommand.
Use PAIFU_PRODUCT_VERSION and PAIFU_RESOURCE_VERSION for version overrides.

| Exit | Meaning |
| --- | --- |
| 0 | Success |
| 2 | CLI usage or replay ID/URL error |
| 3 | Missing or rejected credentials |
| 4 | JP client version, route or RPC compatibility error |
| 5 | Network or gateway error |
| 6 | RPC timeout |
| 7 | Replay unavailable or access rejected |
| 8 | Replay decoding or conversion error |
| 9 | Local output error |

Build from the Epsilon workspace with an existing Go toolchain using
`./paifu-go/build`. The build uses repository-local caches and writes
`.local/bin/paifu`, which the workspace wrapper and Reviewer use. The Go binary
runs without Python, uv, or protoc. See [PROTOCOL.md](PROTOCOL.md) for the
embedded schema and how to refresh it.

## Riichi City (麻雀一番街)

Fill in `email` and `password` under `sites.riichi-city` and update
`version` if the PC client version changes. A successful login caches the SID
and account ID. Fetches reuse that session and retry once after relogin if it
is rejected.

From the Epsilon workspace:

    ./paifu init
    # Edit sites.riichi-city in .local/paifu/auth.json
    ./paifu --site riichi-city auth
    ./paifu --site riichi-city fetch --output ./records 'RECORD_ID'
    ./paifu --site riichi-city fetch --output - 'RECORD_ID'
    ./paifu convert < raw.json > replay.mjai

In the Web Reviewer, choose Riichi City and paste the 20-character record ID.
A trailing `@0` through `@3` is accepted as part of copied input and removed
for retrieval. Choose the analysis seat on the Reviewer confirmation screen.
The converter reports unknown actions or outcomes as errors. Compatibility
has been checked with standard four-player samples.

Tile codes were cross-checked with [Akagi's Riichi City mapping](https://github.com/shinkuan/Akagi/blob/v3/src/bridge/riichi_city/consts.rs).

## Output formats and offline conversion

With `fetch`, the provider is detected from the input by default. Supported
inputs are a Mahjong Soul JP share URL or replay UUID, and a Riichi City
20-character record ID with an optional seat suffix. Pass the input as an
argument or pipe it to stdin. Use `fetch -` to read explicitly from stdin.
Specify `--site SITE` before `fetch` to restrict it to that provider.

    printf '%s\n' "$REPLAY" | ./paifu fetch --output ./records

Use `./paifu -h`, `./paifu fetch -h`, `./paifu --site riichi-city fetch -h`,
or `./paifu convert -h` for usage. `--help` works in the same positions.

| `fetch --format` | Output |
| --- | --- |
| `mjai` (default) | MJAI JSON Lines, `.mjai` |
| `tenhou` | Tenhou /6 editor JSON, `.tenhou.json` |
| `both` | Both files from one download |

`fetch --output DIR` saves in the given directory or the current directory by
default. Use `--output -` for stdout with either single format. `both` requires
directory output.

    ./paifu fetch '<Mahjong Soul JP share URL>' --format both --output ./records
    ./paifu --site riichi-city fetch '<record ID>' --format tenhou --output ./records

Use `convert` to auto-detect MJAI JSON Lines or Tenhou editor JSON. Previously
saved Mahjong Soul and Riichi City source JSON also work as conversion inputs.
Use `--format mjai` (default) or `--format tenhou`. The input is stdin when
FILE is omitted or set to `-`. Output is stdout when `--output` is omitted or
set to `-`. Conversion needs no login.

    ./paifu convert ./records/game.mjai --format tenhou --output ./records/game.tenhou.json
    ./paifu convert ./records/game.tenhou.json --format mjai --output ./records/game.mjai
    ./paifu convert --format tenhou < ./records/game.mjai > ./records/game.tenhou.json

Tenhou editor JSON is the payload for [Tenhou /6](https://tenhou.net/6/)
after `#json=` (URL-encode the JSON when constructing a link). Editor JSON
groups actions by seat and stores a list of dora indicators. MJAI conversion
reconstructs the action order; the timing of kan dora follows Tenhou rules.
Editor score descriptions are preserved as optional MJAI metadata for
round trips. The formats can omit information such as tenpai on a zero-payment
draw or the number of unseen red tiles. MJAI inputs with hidden hands or no
opening scores cannot be exported as a full editor record.

References: [MJAI protocol](https://gimite.net/pukiwiki/index.php?Mjai%20%E9%BA%BB%E9%9B%80AI%E5%AF%BE%E6%88%A6%E3%82%B5%E3%83%BC%E3%83%90),
[Tenhou editor format example](https://note.com/nonomy_mj/n/n0eea314a0b75),
[kobalab's Tenhou JSON writer](https://github.com/kobalab/tenhou-url-log/blob/master/lib/logconv.js),
and [mjai-reviewer's Tenhou JSON reader](https://github.com/Equim-chan/mjai-reviewer/blob/master/convlog/src/conv.rs).
