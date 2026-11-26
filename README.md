# paifu

Download Mahjong Soul JP and Riichi City replays and convert between MJAI
JSON Lines and Tenhou /6 editor JSON.

## Commands

### `init` and `migrate`

Run `paifu init` to create a private config template (mode `0600`). The default
is `$XDG_CONFIG_HOME/paifu/auth.json`, or `~/.config/paifu/auth.json` if unset.
Fill in the credentials for the sites you use.

```json
{
  "sites": {
    "mahjong-soul": { "uid": "", "token": "" },
    "riichi-city": { "email": "", "password": "", "version": "2.0.6.31622" }
  }
}
```

`init` preserves existing files. Run `paifu migrate` to merge the old flat
`auth.json` and its sibling `riichi-city.json` into the shared layout.

### `auth` and `doctor`

```sh
paifu auth check
paifu --site riichi-city auth check
paifu doctor
```

`auth check` checks all configured sites unless `--site` is given. Empty
entries are skipped and failed checks produce a nonzero exit status.
`paifu auth` prompts for a Yostar UID and token. Use `auth --stdin` to enter
those credentials as JSON. `paifu --site riichi-city auth` signs in with the
configured email and password. `doctor` checks the Mahjong Soul JP route and
client versions.

### `fetch`

Pass a Mahjong Soul JP share URL or replay UUID, or a Riichi City
20-character record ID with an optional `@0` through `@3` suffix. The site
is detected automatically unless `--site` is given.

```sh
paifu fetch "$REPLAY"
printf '%s\n' "$REPLAY" | paifu fetch --format both --output ./records
```

Omit the replay argument or use `-` to read one line from stdin.
`--format mjai` (default) writes `.mjai`, `--format tenhou` writes
`.tenhou.json`, and `--format both` saves both from one download.
`--output DIR` defaults to the current directory. Use `--output -` for
stdout with a single format.

### `convert`

```sh
paifu convert game.mjai --format tenhou --output game.tenhou.json
paifu convert game.tenhou.json --format mjai --output game.mjai
```

Conversion is offline and auto-detects MJAI JSON Lines, Tenhou editor JSON,
and saved source JSON from either provider. Input defaults to stdin, output
defaults to stdout, and the output format defaults to MJAI. Full editor
export requires visible hands and opening scores. Some details, such as
tenpai status in a zero-payment draw, may be unavailable after conversion.

Tenhou editor files are the JSON payload for [Tenhou /6](https://tenhou.net/6/).
URL-encode the payload when adding it after `#json=`.
See the [editor format example](https://note.com/nonomy_mj/n/n0eea314a0b75)
and the [MJAI protocol](https://gimite.net/pukiwiki/index.php?Mjai%20%E9%BA%BB%E9%9B%80AI%E5%AF%BE%E6%88%A6%E3%82%B5%E3%83%BC%E3%83%90).

## Global options

Pass `--config FILE` or `--site SITE` before the command. Sessions are stored
separately by site and config path under `$XDG_STATE_HOME/paifu` (default
`~/.local/state/paifu`). `PAIFU_CONFIG_DIR` and `PAIFU_STATE_DIR` override the
default directories. Run `paifu -h` or `paifu COMMAND -h` for usage.

## Build

With Go installed, run `go build -o paifu .`. See [PROTOCOL.md](PROTOCOL.md)
for the embedded Mahjong Soul schema.
