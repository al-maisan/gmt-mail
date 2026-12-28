<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="assets/logo.svg">
    <img src="assets/logo.svg" alt="gmt-mail logo" width="200">
  </picture>
</p>

# gmt-mail

[![CI](https://github.com/al-maisan/gmt-mail/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/al-maisan/gmt-mail/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/al-maisan/gmt-mail)](https://github.com/al-maisan/gmt-mail/releases/latest)
[![Go version](https://img.shields.io/github/go-mod/go-version/al-maisan/gmt-mail)](https://github.com/al-maisan/gmt-mail/blob/master/go.mod)
[![License](https://img.shields.io/github/license/al-maisan/gmt-mail)](LICENSE)

**Mail merge for the terminal:** one config file, one template, one personal email per recipient.

Send the same email to many people, each copy personalized, straight from the terminal. You keep the recipients and their details in a TOML file and the text in a template. `gmt-mail` fills in each person's values and sends every copy from your own SMTP account (Gmail, Fastmail, your company server, …) over TLS.

![gmt-mail demo: validate, dry run, then send](docs/demo/demo.gif)

## Example

`config.toml`:

```toml
[general]
from = '"Frodo Baggins" <frodo@shire.example>'
subject = "Your seat at the %EVENT%, %FN%"

[[recipients]]
email = "sam@shire.example"
first = "Samwise"
data = { EVENT = "Long-expected Party", SEAT = "12" }

[[recipients]]
email = "merry@shire.example"
first = "Meriadoc"
data = { EVENT = "Long-expected Party", SEAT = "7" }
```

`template.eml`:

```
Hi %FN%,

your seat at the %EVENT% is number %SEAT%.

Cheers,
Frodo
```

`gmt-mail -dry-run -config-path config.toml -template-path template.eml` shows what each person gets:

```
--
"Samwise" <sam@shire.example>
Subject: Your seat at the Long-expected Party, Samwise
Hi Samwise,

your seat at the Long-expected Party is number 12.

Cheers,
Frodo
```

Drop `-dry-run` to send. One line per message, then a summary:

```

Sending emails now..
[1/2] - Samwise <sam@shire.example>
[2/2] - Meriadoc <merry@shire.example>

Done: 2 sent, 0 failed, 2 total
```

The files of the GIF above (the same example with a third recipient) are in [`docs/demo/`](docs/demo/).

## Why gmt-mail?

- **One binary, no setup.** No Python environment, mail client or web service. It runs the same on a laptop, a server or in CI.
- **Safe to run.** `-validate` checks the config, the addresses, the attachments and every placeholder before anything is sent. `-dry-run` prints every message. Unknown config keys and leftover `%KEY%` placeholders are errors, not silent mistakes.
- **Secure by default.** TLS is mandatory (STARTTLS, or implicit TLS on port 465), with no plaintext fallback. The password comes from the environment and is never logged.
- **Personal, not a newsletter.** Each person gets a normal email from your own address, with per-recipient Cc and attachments. Replies come back to you.
- **Plain text or Markdown.** With `-markdown` each message carries the Markdown as text plus an HTML rendering, so links, bold text and lists show up.
- **Robust sending.** Retries, reconnects on a retry when the server drops the connection, an optional delay between messages, and a summary with a clear exit code.

It is meant for tens to a few hundred personal messages, not for newsletters. See [how it compares](docs/comparison.md) with mail-merge scripts, Thunderbird and Mailchimp.

## Contents

- [Install](#install)
- [Quick start](#quick-start)
- [Usage](#usage)
- [Configuration](#configuration)
- [How it works](#how-it-works)
- [Security](#security)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [License](#license)

## Install

    $ brew install al-maisan/tap/gmt-mail                    # macOS, Linux
    $ sudo add-apt-repository ppa:al-maisan/gmt-mail && sudo apt install gmt-mail   # Ubuntu
    $ sudo dnf copr enable al-maisan/gmt-mail && sudo dnf install gmt-mail          # Fedora
    $ go install github.com/al-maisan/gmt-mail@latest        # Go 1.26+

Signed prebuilt binaries (Linux, macOS, Windows), `.deb` packages, a container image and building from source: see [docs/install.md](docs/install.md).

## Quick start

Create sample files to edit:

    $ gmt-mail -sample-config > config.toml
    $ gmt-mail -sample-template > template.eml

Keep the recipients in a spreadsheet instead? Export it as CSV and pass `-recipients-path people.csv` (`gmt-mail -sample-csv` prints an example); see [Recipients from a CSV file](docs/usage.md#recipients-from-a-csv-file).

Put your SMTP account in a `.env` file in the same directory (Gmail needs an [App Password](https://myaccount.google.com/apppasswords); [`.env.example`](.env.example) has other providers):

    SMTP_HOST=smtp.gmail.com
    SMTP_PORT=587
    SENDER_EMAIL=you@gmail.com
    SENDER_PASSWORD=your-app-password

Check, preview, then send:

    $ gmt-mail -validate -config-path config.toml -template-path template.eml
    $ gmt-mail -dry-run -config-path config.toml -template-path template.eml
    $ gmt-mail -config-path config.toml -template-path template.eml

`-validate` and `-dry-run` need no SMTP account, so you can try them before you create the `.env` file.

## Usage

    $ gmt-mail [flags] -config-path config.toml -template-path template.eml

`-config-path` and `-template-path` are required, except with `-version` and the `-sample-*` flags.

| Flag | Default | What it does |
|------|---------|--------------|
| `-config-path <file>` | | The TOML config file |
| `-template-path <file>` | | The template file (the body of the email) |
| `-recipients-path <file>` | | Read the recipients from a CSV file; the config then has no `[[recipients]]` |
| `-csv-attachments` | off | Allow the `attachments` and `attachments_extra` columns in that CSV |
| `-markdown` | off | The template is Markdown: send it as text plus an HTML rendering |
| `-validate` | off | Check config, template and attachments; send nothing |
| `-dry-run` | off | Print every message; send nothing |
| `-delay <duration>` | `0` | Wait between messages, e.g. `1s`, `500ms` |
| `-retries <n>` | `1` | Retries per failed send |
| `-retry-delay <duration>` | `2s` | Wait before a retry |
| `-timeout <duration>` | `30s` | SMTP connect/send timeout, must be > 0; covers the full attachment upload |
| `-sample-config` | | Print a sample config |
| `-sample-template` | | Print a sample template |
| `-sample-csv` | | Print a sample recipients CSV |
| `-version` | | Print the version |

More examples:

    $ gmt-mail -dry-run -config-path general.toml -recipients-path people.csv -template-path template.eml
    $ gmt-mail -markdown -dry-run -config-path config.toml -template-path template.md
    $ gmt-mail -delay 1s -retries 3 -config-path config.toml -template-path template.eml

Exit codes, for scripts and CI:

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Usage error: `-config-path` or `-template-path` is missing, `-retries`, `-delay` or `-retry-delay` is negative, or `-timeout` is not above 0 |
| 2 | Unknown flag or a flag value that can't be parsed (e.g. `-retries abc`); config, recipients CSV, template or attachment file error |
| 3 | SMTP error: connection or login failed, or an SMTP variable is missing or invalid |
| 4 | One or more emails failed to send |

## Configuration

**SMTP account**: four environment variables, all required for sending. A `.env` file in the working directory is loaded if it exists; only these four variables are loaded from it (any other key is ignored with a warning), and variables already set in the environment win over it.

| Variable | Value |
|----------|-------|
| `SMTP_HOST` | SMTP server, e.g. `smtp.gmail.com` |
| `SMTP_PORT` | `465` for implicit TLS; any other port (e.g. `587`) uses STARTTLS |
| `SENDER_EMAIL` | Login name |
| `SENDER_PASSWORD` | Login password (Gmail: an App Password) |

**Config file** (TOML), section `[general]`:

| Key | Required | Description |
|-----|----------|-------------|
| `from` | yes | Sender name and address that recipients see |
| `subject` | yes | Subject line; placeholders work here |
| `cc` | no | List of Cc addresses |
| `reply_to` | no | Reply-To address |
| `attachments` | no | List of file paths to attach |

One `[[recipients]]` entry per person:

| Key | Required | Description |
|-----|----------|-------------|
| `email` | yes | Recipient address, unique in the file |
| `first` | yes | First name, not blank |
| `last` | no | Last name |
| `data` | no | Your own values for placeholders, e.g. `{ SEAT = "12" }` |
| `cc` / `cc_extra` | no | Replaces / is added to the Cc of `[general]` (set one, not both) |
| `attachments` / `attachments_extra` | no | Replaces / is added to the attachments of `[general]` (set one, not both) |

**Placeholders** in the subject and the template: `%FN%` (first name), `%LN%` (last name), `%EA%` (email address) and `%KEY%` for every key in `data`, written in uppercase.

The full rules (CSV columns, Markdown, Cc handling) are in [docs/usage.md](docs/usage.md).

## How it works

```mermaid
flowchart LR
    A[config.toml<br>or CSV] --> C[Check everything,<br>fill in the placeholders]
    B[template] --> C
    C -->|"-validate"| D[Report and stop]
    C -->|"-dry-run"| E[Print every message<br>and stop]
    C --> F[Connect to your SMTP<br>server over TLS]
    F --> G[Send one message<br>per recipient]
    G --> H[Summary<br>and exit code]
```

1. All messages are prepared and checked before the first one is sent: config keys, addresses, placeholders, attachment files. Any error stops the run with exit code 2, so a typo does not leave you with a half-sent batch.
2. `gmt-mail` logs in to your SMTP server once and sends the messages one after the other over that connection.
3. A temporary failure is retried (`-retries`, `-retry-delay`); a permanent rejection (5xx) is not. If the server drops the connection, `gmt-mail` reconnects, but only as part of a retry: keep `-retries` at 1 or more. With `-retries 0` a drop between two messages is not repaired, so the messages after it fail (exit code 4). One case reconnects whatever `-retries` is: if the connection drops after a message's data was sent but before the server's reply, that message is reported as `may have been delivered, not retried` and counts as failed, and `gmt-mail` reconnects for the next one.
4. A message that fails does not stop the batch. The summary counts sent and failed messages, and the exit code is 4 if any failed.

## Security

- **TLS always.** Port 465 uses implicit TLS, every other port must offer STARTTLS. There is no plaintext fallback and no flag to switch certificate checks off.
- **Credentials stay out of files you share.** They come from the environment or `.env` only, never from the config file or a flag. Keep `.env` out of version control.
- **Only SMTP variables are loaded from `.env`.** Any other key in `.env` (such as `SSL_CERT_FILE`, `SSL_CERT_DIR` or `HTTPS_PROXY`) is ignored with a warning that names the key but never its value, and exported environment variables always win. Still use only a `.env` you trust (not one from a cloned repo or a shared folder): if you have not exported `SMTP_HOST`, someone else's `.env` can point it at their server and receive your password.
- **A CSV cannot attach your files by default.** Its attachment columns are rejected unless you pass `-csv-attachments`. Run `-dry-run` on a CSV from someone else before sending.
- **Values are data, not markup.** With `-markdown`, a recipient's value never becomes Markdown or HTML in the HTML part.
- Login uses SMTP AUTH PLAIN (inside TLS) only. A server that doesn't offer it fails the connection (exit code 3).

Found a vulnerability? See [SECURITY.md](SECURITY.md).

## Documentation

- [Usage](docs/usage.md): SMTP setup, config file, template variables, dry run, exit codes, CLI reference. Also `man gmt-mail`.
- [Installing](docs/install.md), including how to verify a download.
- [Contributing](CONTRIBUTING.md): development and releasing.
- [Security](SECURITY.md): report a vulnerability privately.

## Contributing

Bug reports, docs fixes and features are welcome. `make build`, `make test` and `make lint` are the targets you need; [CONTRIBUTING.md](CONTRIBUTING.md) has the rest. For anything bigger than a small fix, please open an [issue](https://github.com/al-maisan/gmt-mail/issues) first.

## License

[GNU General Public License v3](LICENSE)
