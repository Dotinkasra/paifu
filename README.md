# paifu

Download Mahjong Soul JP, Riichi City, and Holojong replays and convert between MJAI
JSON Lines and Tenhou /6 editor JSON.

## Usage

```text
paifu [GLOBAL OPTIONS] COMMAND [ARGS]
```

Put global options before the command. Use `paifu -h` or
`paifu COMMAND -h` for help. `--help` is equivalent to `-h`.

## Commands

### `init` and `migrate`

```text
paifu [--config FILE] init
paifu [--config FILE] migrate
```

Both commands take no positional arguments. Run `paifu init` to create a private config template (mode `0600`). The default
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
`auth.json` and its sibling `riichi-city.json` into the shared layout. With `--config FILE`, both commands act on the named
file, and `migrate` skips the sibling file.

### `auth`

```text
paifu [--site SITE] [--config FILE] auth [check | register [--stdin] | --stdin]
```

| Argument or option | Behavior |
| --- | --- |
| Omitted | Prompts for a Yostar UID and token. With `--site riichi-city`, signs in using the saved email, password and version. |
| `check` | Checks saved credentials for all configured sites, or just the site named by `--site`. Empty entries are skipped during an all-site check. Any failure returns a nonzero exit status. |
| `register` | Prompts for a Yostar UID and token and saves them after successful authentication. Available for Mahjong Soul. |
| `--stdin` | Reads `{"uid":"…","token":"…"}` from stdin instead of prompting. Available for Mahjong Soul as `auth --stdin` or `auth register --stdin`. |

### `doctor`

```text
paifu [--timeout SECONDS] [--product-version VERSION] [--resource-version VERSION] doctor
```

Checks the Mahjong Soul JP route and client versions. Takes no positional
arguments. Version overrides and timeout are [global options](#global-options).

### `fetch`

```text
paifu [--site SITE] [--config FILE] fetch [--format FORMAT] [--output DIR|-] [REPLAY|-]
```

| Argument or option | Behavior |
| --- | --- |
| `REPLAY` | Mahjong Soul JP share URL or replay UUID, or a Riichi City 20-character record ID with an optional `@0` through `@3` suffix. Holojong accepts an official CDN URL, a UUID with `@0` through `@3`, or a bare UUID with `--site holojong`. The input determines the site unless `--site` is specified. |
| `-` or omitted `REPLAY` | Reads one line from stdin. At an interactive terminal, specify `-` to read from stdin. |
| `--format mjai\|tenhou\|both` | Writes `.mjai` (default), `.tenhou.json`, or both files from one download. |
| `--output DIR` | Saves files in the specified directory. Accepts absolute paths and paths relative to the current directory, which is the default. |
| `--output -` | Writes to stdout. Available with a single format. |

```sh
paifu fetch "$REPLAY"
paifu --site holojong fetch "$HOLOJONG_UUID" --format both
printf '%s\n' "$REPLAY" | paifu fetch --format both --output ./records
```

Holojong fetches directly from the official CDN and needs no credentials.

### `convert`

```text
paifu convert [--format FORMAT] [--output FILE|-] [FILE|-]
```

| Argument or option | Behavior |
| --- | --- |
| `FILE` | Reads a local replay file. Use `-` or omit the argument to read from stdin. |
| `--format mjai\|tenhou` | Writes MJAI JSON Lines (default) or Tenhou /6 editor JSON. |
| `--output FILE` | Writes to the specified file using an absolute or relative path. Use `-` or omit the option to write to stdout. |

```sh
paifu convert game.mjai --format tenhou --output game.tenhou.json
paifu convert game.tenhou.json --format mjai --output game.mjai
```

Conversion is offline and auto-detects MJAI JSON Lines, Tenhou editor JSON,
saved Mahjong Soul or Riichi City source JSON, and Holojong `.rec` files. Full editor
export requires visible hands and opening scores. Some details, such as
tenpai status in a zero-payment draw, may be unavailable after conversion.

Tenhou editor files are the JSON payload for [Tenhou /6](https://tenhou.net/6/).
URL-encode the payload when adding it after `#json=`.
See the [editor format example](https://note.com/nonomy_mj/n/n0eea314a0b75)
and the [MJAI protocol](https://gimite.net/pukiwiki/index.php?Mjai%20%E9%BA%BB%E9%9B%80AI%E5%AF%BE%E6%88%A6%E3%82%B5%E3%83%BC%E3%83%90).

## Global options

| Option | Behavior |
| --- | --- |
| `--config FILE` | Selects a credential JSON file. Defaults to the file described under [init](#init-and-migrate). |
| `--site SITE` | Selects `mahjong-soul`, `riichi-city`, or `holojong`. Without it, `fetch` detects the site, `auth check` checks all configured sites, and `auth` uses Mahjong Soul. |
| `--timeout SECONDS` | Sets the network request timeout. Defaults to 20 seconds. Accepts positive values up to 86400. |
| `--product-version VERSION` | Overrides the discovered Mahjong Soul JP product version. Defaults to `PAIFU_PRODUCT_VERSION` when set. |
| `--resource-version VERSION` | Overrides the discovered Mahjong Soul JP resource version. Defaults to `PAIFU_RESOURCE_VERSION` when set. |

Sessions are stored separately by site and config path under
`$XDG_STATE_HOME/paifu` (default `~/.local/state/paifu`).
`PAIFU_CONFIG_DIR` and `PAIFU_STATE_DIR` override the default directories.

## Build

With Go installed, run `go build -o paifu .`. See [PROTOCOL.md](PROTOCOL.md)
for the embedded Mahjong Soul schema.


## Acknowledgments

Thanks to [Hot6Mania and the holo-paipu contributors](https://github.com/Hot6Mania/holo-paipu)
for documenting Holojong's public replay CDN, the MessagePack/LZ4 replay
container, and its event schema. The
[replay format specification](https://github.com/Hot6Mania/holo-paipu/blob/main/docs/PAIPU_API_SPEC.md)
served as a reference for paifu's Go implementation.
