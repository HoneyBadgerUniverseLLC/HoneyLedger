<p align="center"><img src="hb-classic-banner.svg" alt="Honey Ledger — Personal finance under your control" width="960"></p>

# Honey Ledger

**Your finances. Your computer. Your data.**

[![CI](https://github.com/HoneyBadgerUniverseLLC/Honey_Ledger/actions/workflows/ci.yml/badge.svg)](https://github.com/HoneyBadgerUniverseLLC/Honey_Ledger/actions/workflows/ci.yml)

Windows · macOS · Linux · Free and open source

Honey Ledger is a local-first personal finance application with native Microsoft Money file support.

## Two applications

| Application | Purpose |
|---|---|
| **Honey Ledger** | Manage accounts, transactions, spending, and financial history. |
| **[HB SunRise](apps/sunrise/README.md)** | Recover, inspect, validate and export historical Microsoft Money data without importing it into a new ledger. |

## Microsoft Money support

Open supported `.mny` databases and `.mbf` backups directly, including files created decades ago. Microsoft Money itself is not required.

- Recover accounts, categories, transactions, transfers and splits.
- Import into Honey Ledger or export through SunRise to CSV, TSV, Excel, JSON or QIF.
- Investment activity is not imported; password-protected files and Money 2000 or earlier are not supported.

[Migration guide](docs/USER_GUIDE.md#migrating-from-microsoft-money-or-quicken) · [File format reference](docs/MONEY_FILE_FORMAT.md)

## Highlights

- Account management, reconciliation, recurring transactions and shared expenses.
- Financial reports, cash flow, net worth and local analysis.
- Imports from QIF, OFX, QFX, CSV, Excel and other formats.
- 159 currencies, 19 languages and light/dark themes.
- SQLite by default; optional MySQL or PostgreSQL.
- No telemetry or required cloud account. Optional network features can be disabled.

## Get started

**Honey Ledger:** [Downloads](https://github.com/HoneyBadgerUniverseLLC/Honey_Ledger/releases) · [Installation guide](docs/INSTALLATION.md)

Run from source:

```sh
git clone https://github.com/HoneyBadgerUniverseLLC/Honey_Ledger.git
cd Honey_Ledger
./run.sh
```

**HB SunRise:** [Application guide](apps/sunrise/README.md) · [Build and release notes](docs/SUNRISE_CONSOLIDATION.md)

## Documentation

[User guide](docs/USER_GUIDE.md) · [Configuration](docs/CONFIGURATION.md) · [Security](SECURITY.md) · [API](docs/API_REFERENCE.md) · [CLI](docs/CLI_REFERENCE.md) · [Architecture](docs/ARCHITECTURE.md) · [Development](docs/DEVELOPMENT.md) · [Contributing](docs/CONTRIBUTING.md) · [Changelog](CHANGELOG.md)

## License

[GPL-3.0-or-later](LICENSE) · © 2020–2026 [Honey Badger Universe LLC](https://github.com/HoneyBadgerUniverseLLC)
