# paifu

Standalone Mahjong Soul JP and Riichi City replay downloader. The default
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

The last command writes only the Reviewer-compatible JSON to stdout. Diagnostics
use stderr. Use auth to update the selected credential file.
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
| 8 | Protobuf or replay decoding error |
| 9 | Local output error |

Build from this repository with an existing Go toolchain using ./build. The
build uses a repository-local cache and writes ../paifu. No Python,
uv, or protoc is needed to run the resulting binary. See PROTOCOL.md for the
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
    ./paifu --site riichi-city convert < raw.json > replay.mjai

In the Web Reviewer, choose Riichi City and paste the 20-character record ID.
A trailing `@0` through `@3` is accepted as part of copied input and removed
for retrieval. Choose the analysis seat on the Reviewer confirmation screen.
`fetch` and `convert` produce MJAI JSON Lines. The converter reports unknown
actions or outcomes as errors. Compatibility has been checked with standard
four-player samples.

Tile codes were cross-checked with [Akagi's Riichi City mapping](https://github.com/shinkuan/Akagi/blob/v3/src/bridge/riichi_city/consts.rs).
