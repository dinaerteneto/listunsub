🇺🇸 English | 🇧🇷 [Português](README.pt-br.md)

# listunsub

![Version](https://img.shields.io/badge/version-0.8.0-informational) ![Go](https://img.shields.io/badge/go-1.25%2B-00ADD8) ![License](https://img.shields.io/badge/license-MIT-green)

Open-source (MIT) toolkit for email unsubscribe hygiene. Two parts:

1. **Go library** — parses `List-Unsubscribe` (RFC 2369) and `List-Unsubscribe-Post` (RFC 8058) headers to determine how a sender can be unsubscribed. Zero external dependencies.
2. **CLI** (`listunsub-cli`) — connects to your inbox, scans it, and lists each sender along with whether it supports true one-click unsubscribe.

## Why?

- **For developers**: skips the manual work of parsing unsubscribe headers when building anything email-related.
- **For technical users**: gives visibility into which newsletters/senders can be cleanly unsubscribed without digging through email one by one.

## Privacy

Everything runs locally. Credentials never leave your machine. Google OAuth (you see the consent screen, never your password). Token stored in your OS keychain. No backend, no database, no data collection.

## Installation

### Library

```bash
go get github.com/dinaerteneto/listunsub
```

### CLI

```bash
go install github.com/dinaerteneto/listunsub/cmd/listunsub-cli@latest
```

Or clone and build locally:

```bash
git clone https://github.com/dinaerteneto/listunsub.git
cd listunsub/cmd/listunsub-cli
go build -o listunsub-cli .
```

## Usage — Library

```go
package main

import (
    "fmt"
    "log"

    "github.com/dinaerteneto/listunsub"
)

func main() {
    listUnsub := "<mailto:unsub@substack.com>, <https://example.substack.com/unsubscribe>"
    listUnsubPost := "List-Unsubscribe=One-Click"

    result, err := listunsub.Parse(listUnsub, listUnsubPost)
    if err != nil {
        log.Fatalf("parse failed: %v", err)
    }

    fmt.Printf("Mailto URI: %s\n", result.MailtoURI)
    fmt.Printf("HTTP URL:   %s\n", result.HTTPURL)
    fmt.Printf("One-click:  %v\n", result.SupportsOneClick)
}
```

## Usage — CLI

### Prerequisite: Google OAuth credentials

The CLI needs a Google Cloud Client ID and Client Secret to complete the OAuth flow.

1. Go to [Google Cloud Console](https://console.cloud.google.com/apis/credentials)
2. Create a project (or select an existing one)
3. Go to **APIs & Services** → **Library** → search **"Gmail API"** → **Enable**
4. Go to **Credentials** → **Create credentials** → **OAuth client ID**
5. Application type: **Desktop app**
6. Give it a name (e.g. `listunsub-cli`) and click **Create**
7. Copy the **Client ID** and **Client Secret** from the credentials screen
8. Go to **Audience** → **Test users** section → **Add users** → add your Gmail address

> **Why step 8?** While the OAuth app is in **Testing** mode (default for a new project), only emails registered as test users can log in. Without this step the browser shows `Error 403: access_denied` — "app has not completed the Google verification process". You don't need to submit the app for full Google verification; Testing mode accepts up to 100 test users without it.

Export the variables in your terminal:

```bash
export LISTUNSUB_GMAIL_CLIENT_ID="your-client-id-here"
export LISTUNSUB_GMAIL_CLIENT_SECRET="your-client-secret-here"
```

### 1. Connect your Gmail account

```bash
listunsub-cli setup
```

The wizard asks for your Gmail address, opens the browser for OAuth consent, tests the connection, and stores the credential in your OS keychain.

### 2. List senders

```bash
listunsub-cli list
```

Shows a table with sender, message count, and one-click unsubscribe support.

```
Sender                      Messages  One-Click
------                      --------  ---------
news@substack.com           42        Yes
alerts@mailchimp.com        15        No
noreply@sendgrid.net        8         Yes
```

Optional flags:
- `--email` — pick which account to scan (default: first configured)
- `--show-links` — show unsubscribe URLs/mailto
- `-v`, `--verbose` — show scan progress (page and messages processed), useful for large inboxes
- `-o`, `--output` — save results as JSON at the given path (sender, count, one-click, mailto/http)
- `-d`, `--output-dir` — output directory for incremental saving (default `./output/`)
- `-q`, `--query` — Gmail search query (default `has:unsubscribe`)
- `--start-page N` — start scanning at page N (1-based)
- `--stop-page M` — stop after page M
- `--scan-all` — ignore the search filter, scan all messages

```bash
# Incremental scan with progress and JSON output
listunsub-cli list -v -o unsubscribes.json

# Scan with a custom filter
listunsub-cli list -q "from:(newsletter OR noreply)" -v

# Scan a specific page range
listunsub-cli list --start-page 10 --stop-page 20 -v
```

#### Incremental saving

When you use `-v` (verbose), `list` automatically saves results into timestamped directories:

```
output/
└── run-20260723-143022/
    ├── manifest.json       # run metadata
    ├── page-001.json       # senders from page 1
    ├── page-002.json       # senders from page 2
    └── ...
```

If the process is interrupted, progress is already saved. To resume:

```bash
# Auto-resume: continues where it left off (last 24h)
listunsub-cli list -v

# Or manually resume from a specific page
listunsub-cli list --start-page 51 -v
```

### 3. Manage accounts

```bash
# See connected accounts
listunsub-cli config list

# Remove an account
listunsub-cli config remove user@gmail.com
```

### 4. Unsubscribe from a sender

```bash
# Dry-run (default): shows what would be sent
listunsub-cli unsubscribe news@substack.com

# Run the actual unsubscribe
listunsub-cli unsubscribe news@substack.com --execute

# Force a specific method
listunsub-cli unsubscribe news@substack.com --method=http
listunsub-cli unsubscribe news@substack.com --method=mailto
```

The command fetches the sender's headers, detects the unsubscribe method (HTTP one-click or mailto), and asks for confirmation before executing. Dry-run is the default to avoid accidents.

#### Batch unsubscribe

To unsubscribe from multiple senders at once, use the JSONs generated by `list`:

```bash
# Batch dry-run: shows what it would do (no execution)
listunsub-cli unsubscribe --from-latest-run

# Run batch with individual confirmation
listunsub-cli unsubscribe --from-latest-run --execute

# Run batch without confirmation (silent mode)
listunsub-cli unsubscribe --from-latest-run --execute --yes

# From a specific JSON file
listunsub-cli unsubscribe --from-json output/run-*/page-001.json --execute --yes
```

Batch mode:
- Reads senders directly from the JSONs (no re-calling the Gmail API)
- Rate limiting: max 5 concurrent requests + 200ms delay
- Exponential backoff on rate limit (429)
- Verifies the HTTP response (status + body keywords)
- Progress output: `[1/42] sender ✓ http (200)`
- Final summary: `Done: 38 succeeded, 3 failed, 1 skipped`

### 5. Clean up senders' emails

To remove all emails from scanned senders, use the `clean` command:

```bash
# Dry-run (default): shows how many emails would be moved to trash
listunsub-cli clean --from-latest-run

# Run the actual cleanup
listunsub-cli clean --from-latest-run --execute

# Run without confirmation (silent mode)
listunsub-cli clean --from-latest-run --execute --yes

# From a specific JSON file
listunsub-cli clean --from-json output/run-*/page-001.json --execute --yes
```

The `clean` command:
- Fetches all of each sender's emails via the Gmail API
- Moves the emails to **Trash** (recoverable for 30 days)
- Rate limiting: max 5 concurrent requests + 200ms delay
- Progress output: `[1/42] sender ✓ 15/15 trashed`
- Final summary: `Done: 38 succeeded, 3 failed, 1 skipped`

> **Note**: the `gmail.modify` scope is required for this feature. If you never authorized this scope, run `listunsub-cli setup --email <email>` to re-authorize.

### Real run

`list -v` followed by `clean --execute` against a personal inbox that had years of forgotten subscriptions (sender names anonymized):

![listunsub-cli finding 55,214 messages across 340 senders, then moving them all to trash](assets/terminal-demo.png)

### 6. Adding a new adapter

The CLI uses the **Adapter** pattern with a `MailSource` interface that abstracts the email provider. Adding support for a new provider (Outlook, Yahoo, generic IMAP) only requires:

1. Creating a new file in `cmd/listunsub-cli/adapters/`
2. Implementing the `MailSource` interface
3. Registering it in `factory.go`

### Step 1: Create the adapter

```go
// cmd/listunsub-cli/adapters/outlook.go
package adapters

import (
    "context"
    "fmt"
)

// OutlookAdapter implements MailSource for Outlook/Hotmail via IMAP.
type OutlookAdapter struct {
    email string
    store keychain.Store
    // ... IMAP connection fields
}

// NewOutlookAdapter creates a new Outlook adapter.
func NewOutlookAdapter(email string, store keychain.Store) *OutlookAdapter {
    return &OutlookAdapter{email: email, store: store}
}

// Fetch implements MailSource.
func (o *OutlookAdapter) Fetch(ctx context.Context, targetSenders []string, opts *FetchOptions) ([]RawHeaders, error) {
    // 1. Connect via IMAP using keychain credentials
    // 2. Fetch messages with List-Unsubscribe headers
    // 3. Respect opts.StartPage, opts.StopPage, opts.SearchQuery
    // 4. Call opts.OnPageComplete if provided
    // 5. Return []RawHeaders
    return nil, fmt.Errorf("not yet implemented")
}
```

### Step 2: Register in the factory

```go
// cmd/listunsub-cli/adapters/factory.go
func New(email string, store keychain.Store) (MailSource, error) {
    // ... email validation ...

    domain := strings.ToLower(email[at+1:])

    switch domain {
    case "gmail.com":
        return NewGmailAdapter(email, store), nil
    case "outlook.com", "hotmail.com":
        return NewOutlookAdapter(email, store), nil  // ← new
    default:
        return nil, fmt.Errorf("provider for %q not supported", domain)
    }
}
```

### Step 3: Test

```go
// cmd/listunsub-cli/adapters/outlook_test.go
func TestOutlookAdapter_Fetch(t *testing.T) {
    // Mock IMAP connection, test header extraction
}
```

**Done.** The CLI now supports Outlook without any changes to the `setup`, `list`, or `config` commands. The adapter pattern fully isolates provider-specific logic.

## Project structure

```
listunsub/
├── go.mod                          # library module (zero external deps)
├── listunsub.go                    # Parse, ParseOneClickPost, Result
├── errors.go                       # ErrEmptyHeader, ErrMalformedHeader
├── listunsub_test.go               # table-driven tests
├── testdata/                       # anonymized fixtures
│   ├── substack/
│   ├── mailchimp/
│   └── sendgrid/
├── examples/basic/main.go          # library usage example
├── output/                         # incremental saving (generated by list)
│   └── run-YYYYMMDD-HHMMSS/
│       ├── manifest.json
│       └── page-NNN.json
├── cmd/listunsub-cli/              # CLI module (isolated go.mod)
│   ├── main.go                     # cobra bootstrap
│   ├── commands/                   # setup, list, config, unsubscribe
│   ├── usecases/                   # ListUseCase, SetupUseCase, UnsubscribeUseCase
│   ├── adapters/                   # MailSource, factory, GmailAdapter
│   ├── config/                     # YAML config
│   ├── keychain/                   # go-keyring wrapper
│   └── anonymize/                  # personal data scrubbing (dev-only)
```

## MVP scope

- **Gmail only** — IMAP providers (Outlook, Hotmail, Yahoo) are Phase 2.
- **Detection + execution** — the CLI detects unsubscribe capability AND executes the unsubscribe (HTTP one-click RFC 8058 or mailto).
- **Incremental saving** — results saved page by page, with auto-resume.
- **Batch unsubscribe** — unsubscribes from multiple senders at once from the JSONs.
- **Technical audience** — assumes comfort with a command-line tool.

## Support this project

This project is open-source, MIT licensed. If it saved you time, a coffee helps keep it maintained:

**Pix (Brazil):** `dinaerteneto@gmail.com`

## License

MIT. See [LICENSE](LICENSE).
