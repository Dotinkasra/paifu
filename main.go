package main

import (
	"crypto/rand"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/term"
)

var replayPattern = regexp.MustCompile(`^((?:[0-9]{6}-)?[0-9a-z]{8}(?:-[0-9a-z]{4}){3}-[0-9a-z]{12})(?:_(?:a[0-9]+(?:_[0-3])?|[0-3]))?$`)
var hexPattern = regexp.MustCompile(`^(?:[0-9]{6}-)?[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

func replayID(input string) (string, error) {
	if strings.Contains(input, "://") {
		u, err := url.Parse(input)
		if err != nil || u.Scheme != "https" || u.Hostname() != "game.mahjongsoul.com" ||
			u.User != nil || (u.Port() != "" && u.Port() != "443") {
			return "", fail(2, "Expected a Japanese Mahjong Soul share URL.")
		}
		query, err := url.ParseQuery(u.RawQuery)
		if err != nil || len(query["paipu"]) != 1 {
			return "", fail(2, "Expected one paipu parameter.")
		}
		input = query["paipu"][0]
	}
	match := replayPattern.FindStringSubmatch(strings.ToLower(input))
	if match != nil {
		id := match[1]
		if hexPattern.MatchString(id) {
			return id, nil
		}
		const alphabet = "0123456789abcdefghijklmnopqrstuvwxyz"
		decoded := []byte(id)
		for i, char := range decoded {
			if char != '-' {
				index := strings.IndexByte(alphabet, char)
				decoded[i] = alphabet[((index-i+55)%36+36)%36]
			}
		}
		if hexPattern.Match(decoded) {
			return string(decoded), nil
		}
	}
	return "", fail(2, "Invalid Mahjong Soul replay UUID.")
}

func randomUUID() string {
	var bytes [16]byte
	rand.Read(bytes[:])
	bytes[6] = bytes[6]&0x0f | 0x40
	bytes[8] = bytes[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", bytes[:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:])
}

func saveJSON(root *os.Root, name string, value any) error {
	return saveOutput(root, name, func(out io.Writer) error { return writeJSON(out, value) })
}

func saveOutput(root *os.Root, name string, write func(io.Writer) error) error {
	dir := filepath.Dir(name)
	if err := root.MkdirAll(dir, 0700); err != nil {
		return fail(9, "Could not create the output directory.")
	}
	tmp := filepath.Join(dir, ".paifu-"+randomUUID())
	out, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fail(9, "Could not open an output file.")
	}
	defer root.Remove(tmp)
	err = write(out)
	closeErr := out.Close()
	if err != nil || closeErr != nil || root.Rename(tmp, name) != nil {
		return fail(9, "Could not save output.")
	}
	return nil
}

func writeJSON(output io.Writer, value any) error {
	encoder := json.NewEncoder(output)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func validateCredentials(creds credentials) (credentials, error) {
	creds.UID = strings.TrimSpace(creds.UID)
	creds.Token = strings.TrimSpace(creds.Token)
	if creds.UID == "" || creds.Token == "" {
		return credentials{}, fail(3, "Credentials require uid and token.")
	}
	return creds, nil
}

func registerCredentials(fromStdin bool) (credentials, error) {
	var creds credentials
	if fromStdin {
		if err := json.NewDecoder(io.LimitReader(os.Stdin, 65536)).Decode(&creds); err != nil {
			return creds, fail(3, "Expected credentials JSON with uid and token.")
		}
		creds.Access = ""
		return validateCredentials(creds)
	}
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return creds, fail(3, "Use an interactive terminal or auth --stdin.")
	}
	fmt.Fprint(os.Stderr, "Yostar UID: ")
	if _, err := fmt.Fscanln(os.Stdin, &creds.UID); err != nil {
		return creds, fail(3, "Could not read the UID.")
	}
	fmt.Fprint(os.Stderr, "Yostar OAuth token: ")
	token, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return creds, fail(3, "Could not read the token.")
	}
	creds.Token = string(token)
	return validateCredentials(creds)
}

func usage() {
	fmt.Fprint(os.Stdout, `Usage: paifu [GLOBAL OPTIONS] COMMAND [ARGS]

Commands:
  init       Create a shared credential template
  migrate    Merge legacy credential files
  doctor     Check the Mahjong Soul JP route and versions
  auth       Authenticate with the selected site
  fetch      Download as MJAI (default), Tenhou editor JSON, or both
  convert    Convert between MJAI and Tenhou editor JSON

Global options (before COMMAND):
  --site SITE                 mahjong-soul, riichi-city or holojong
                              fetch auto-detects the site by default
                              auth check defaults to all configured sites
  --config FILE               Select a credential JSON file
  --timeout SECONDS           Request timeout (default: 20)
  --product-version VERSION   Override the Mahjong Soul product version
  --resource-version VERSION  Override the Mahjong Soul resource version
  -h, --help                  Show this help

Use paifu [--site SITE] COMMAND --help for command-specific help.
`)
}

func commandHelp(site, command string) error {
	var usage, description string
	switch command {
	case "init":
		usage = "paifu [--config FILE] init"
		description = "Create a private credential template for both sites. An existing file is preserved."
	case "migrate":
		usage = "paifu [--config FILE] migrate"
		description = "Migrate flat credentials to the shared layout. With the default config, also import the old riichi-city.json."
	case "doctor":
		if site == "mahjong-soul" {
			usage = "paifu [--timeout SECONDS] [--product-version VERSION] [--resource-version VERSION] doctor"
			description = "Check the Mahjong Soul JP route and client versions."
		}
	case "auth":
		if site == "holojong" {
			return fail(2, "Holojong replay downloads do not require authentication.")
		}
		if site == "riichi-city" {
			usage = "paifu --site riichi-city [--config FILE] auth [check]"
			description = "Sign in using the email, password and version under sites.riichi-city."
		} else {
			usage = "paifu [--config FILE] auth [check | register [--stdin] | --stdin]"
			description = "Enter a Yostar UID and token interactively, or use --stdin to read a JSON object with uid and token. Use auth check to check all configured sites, or pass --site before auth to check only that site."
		}
	case "fetch":
		example := "paifu fetch --format both --output ./records REPLAY"
		if site == "holojong" {
			usage = "paifu --site holojong fetch [--format mjai|tenhou|both] [--output DIR|-] [REPLAY|-]"
			description = "Download a Holojong replay by official CDN URL, UUID@seat, or bare UUID. No authentication is required."
			example = "paifu --site holojong fetch --format both --output ./records UUID"
		} else if site == "riichi-city" {
			usage = "paifu --site riichi-city [--config FILE] fetch [--format mjai|tenhou|both] [--output DIR|-] [ID|-]"
			description = "Download a Riichi City replay. ID is the 20-character replay ID, optionally followed by @0 through @3."
			example = "paifu --site riichi-city fetch --format both --output ./records ID"
		} else {
			usage = "paifu [--config FILE] fetch [--format mjai|tenhou|both] [--output DIR|-] [REPLAY|-]"
			description = "Download a replay from a Mahjong Soul JP share URL or replay UUID."
			if site == "" {
				description = "Auto-detect Mahjong Soul JP share URLs or replay UUIDs, Riichi City 20-character replay IDs (with optional @0 through @3), and Holojong official CDN URLs or UUID@seat. Use --site holojong for a bare Holojong UUID."
			}
		}
		description += `

Options:
  REPLAY or -       Read a URL or ID from stdin when omitted or set to -
  --format mjai     MJAI JSON Lines (.mjai, default)
  --format tenhou   Tenhou /6 editor JSON (.tenhou.json)
  --format both     Save both files from one download
  --output DIR      Save in DIR (default: current directory)
  --output -        Write to stdout with mjai or tenhou

Example: ` + example
	case "convert":
		usage = "paifu convert [--format mjai|tenhou] [--output FILE|-] [FILE|-]"
		description = `Convert a replay offline. Detects MJAI JSON Lines, Tenhou /6 editor JSON,
saved Mahjong Soul and Riichi City source JSON, or Holojong .rec files.

Options:
  --format mjai     Write MJAI JSON Lines (default)
  --format tenhou   Write Tenhou /6 editor JSON
  --output FILE     Write to FILE
  --output -        Write to stdout (default)
  FILE or -         Read FILE, or stdin when omitted or set to -

Examples:
  paifu convert game.mjai --format tenhou --output game.tenhou.json
  paifu convert game.tenhou.json --format mjai --output game.mjai`
	default:
		return fail(2, "Unknown command. See paifu --help.")
	}
	if usage == "" {
		return fail(2, "%s is unavailable for %s. See paifu --help.", command, site)
	}
	fmt.Fprintf(os.Stdout, "Usage: %s\n\n%s\n", usage, strings.TrimRight(description, "\n"))
	return nil
}

func run(args []string) error {
	flagsArgs := args
	flags := flag.NewFlagSet("paifu", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	site := flags.String("site", "mahjong-soul", "record provider")
	timeout := flags.Float64("timeout", 20, "")
	product := flags.String("product-version", os.Getenv("PAIFU_PRODUCT_VERSION"), "")
	resource := flags.String("resource-version", os.Getenv("PAIFU_RESOURCE_VERSION"), "")
	config := flags.String("config", "", "credential JSON file")
	if err := flags.Parse(args); err == flag.ErrHelp {
		usage()
		return nil
	} else if err != nil {
		return fail(2, "Invalid options. See paifu --help.")
	}
	args = flags.Args()
	if len(args) == 0 || *timeout <= 0 || math.IsNaN(*timeout) || math.IsInf(*timeout, 0) || *timeout > 86400 {
		return fail(2, "Expected a command and a positive timeout of at most 86400 seconds.")
	}
	command, args := args[0], args[1:]
	if *site != "mahjong-soul" && *site != "riichi-city" && *site != "holojong" {
		return fail(2, "Unknown site. Expected mahjong-soul, riichi-city or holojong.")
	}
	explicitSite := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "site" {
			explicitSite = true
		}
	})
	if command == "fetch" && !explicitSite {
		*site = ""
	}
	if slices.Contains(args, "-h") || slices.Contains(args, "--help") {
		return commandHelp(*site, command)
	}
	if command == "init" || command == "migrate" {
		if len(args) != 0 {
			return fail(2, "%s takes no arguments.", command)
		}
		auth, err := storage(*config)
		if err != nil {
			return err
		}
		if command == "init" {
			return auth.init()
		}
		if err := auth.migrateConfig(); err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, auth.config)
		return nil
	}
	if command == "auth" && slices.Equal(args, []string{"check"}) && !explicitSite {
		return checkConfiguredSites(*config, func(provider string) error {
			return run(append([]string{"--site", provider}, flagsArgs...))
		})
	}
	if command == "convert" {
		return runConvert(args)
	}
	var output outputOptions
	var identifier string
	if command == "fetch" {
		var err error
		output, err = recordArgs(args, false)
		if err != nil {
			return err
		}

		*site, identifier, err = selectReplay(*site, output.input)
		if err != nil {
			return err
		}
	}
	if *site == "holojong" {
		if command != "fetch" {
			return fail(2, "Holojong requires no authentication. Use fetch to download a replay.")
		}
		return runHolo(identifier, output, time.Duration(*timeout*float64(time.Second)))
	}
	if *site == "riichi-city" {
		return runCity(command, args, *config, time.Duration(*timeout*float64(time.Second)), identifier, output)
	}
	var register, fromStdin bool
	switch command {
	case "doctor":
		if len(args) != 0 {
			return fail(2, "%s takes no arguments.", command)
		}
	case "auth":
		register = len(args) == 0
		if len(args) == 1 {
			switch args[0] {
			case "check":
			case "register":
				register = true
			case "--stdin":
				register, fromStdin = true, true
			default:
				return fail(2, "Expected auth, auth --stdin, or auth check.")
			}
		} else if len(args) == 2 && args[0] == "register" && args[1] == "--stdin" {
			register, fromStdin = true, true
		} else if len(args) != 0 {
			return fail(2, "Expected auth, auth --stdin, or auth check.")
		}
	case "fetch":
	default:
		return fail(2, "Unknown command. See paifu --help.")
	}

	c := newClient(time.Duration(*timeout * float64(time.Second)))
	if command == "doctor" {
		v, err := c.discover(*product, *resource)
		if err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "JP route %s found (resource %s, product %s).\n", v.route, v.resource, v.product)
		return nil
	}
	auth, err := storage(*config)
	if err != nil {
		return err
	}

	var creds credentials
	var migrate migration
	if register {
		creds, err = registerCredentials(fromStdin)
	} else {
		creds, migrate, err = auth.load()
	}
	if err != nil {
		return err
	}

	v, err := c.discover(*product, *resource)
	if err != nil {
		return err
	}
	schema, err := protocol()
	if err != nil {
		return fail(8, "Could not load the embedded protobuf schema.")
	}
	l, err := c.connect(v, schema)
	if err != nil {
		return err
	}
	defer l.conn.Close()
	refreshed, err := l.authenticate(v, &creds)
	if err != nil {
		return err
	}
	if refreshed || migrate != noMigration {
		if err := savePrivateJSON(auth.state, session{credentialID(creds), creds.Access}); err != nil {
			return err
		}
	}
	if register || migrate == combinedConfig {
		if err := auth.writeSite("mahjong-soul", creds); err != nil {
			return err
		}
	}
	if command == "auth" {
		fmt.Fprintln(os.Stderr, "JP lobby authentication succeeded.")
		return nil
	}
	result, err := c.fetch(l, v, identifier)
	if err != nil {
		return err
	}
	mjai, err := soulMJAI(result)
	if err != nil {
		return fail(8, "Mahjong Soul conversion failed: %v", err)
	}
	return emitRecords(output, "mahjongsoul_paifu_"+identifier, mjai)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "paifu: %s\n", err)
		os.Exit(status(err))
	}
}
