# paifu

Standalone Mahjong Soul JP replay downloader. The default credential file is
$XDG_CONFIG_HOME/paifu/auth.json (~/.config/paifu/auth.json when unset).
Each config file has its own cached lobby token in
$XDG_STATE_HOME/paifu/sessions/<config-path-hash>/session.json
(under ~/.local/state/paifu when unset). Both files use mode 0600.
The key is based on the resolved absolute config path. Symlinks to the same
file share a session. Editing the UID or token invalidates the cached token.

Run init to create a template, fill in uid and token, and run auth check.
Init preserves an existing file. Auth also accepts interactive registration.

    paifu init
    paifu auth check
    paifu --config ./my-account.json init
    paifu --config ./my-account.json auth check

Pass --config before the command to select any credential JSON file. Set
PAIFU_CONFIG_DIR and PAIFU_STATE_DIR to override the default directories.
Epsilon Reviewer points these at .local/paifu and .local/paifu/state under its
workspace. Existing combined credential files are split after a successful login.
A matching cache from the old shared session.json can be reused and migrated.
A discarded session is regenerated using the configured credentials.

Run from the Epsilon workspace:

    ./.local/bin/paifu doctor
    ./.local/bin/paifu auth
    ./.local/bin/paifu auth check
    ./.local/bin/paifu fetch 'https://game.mahjongsoul.com/?paipu=…' --output ./records
    ./.local/bin/paifu fetch --output - 'https://game.mahjongsoul.com/?paipu=…'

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
build uses a repository-local cache and writes ../.local/bin/paifu. No Python,
uv, or protoc is needed to run the resulting binary. See PROTOCOL.md for the
embedded schema and how to refresh it.
