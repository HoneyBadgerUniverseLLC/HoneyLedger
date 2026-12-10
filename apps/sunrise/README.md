![HB SunRise](hb-classic-banner.svg)

# HB SunRise

An offline desktop and command-line application for recovering historical Microsoft Money data from supported `.mny` files and `.mbf` backups.

Browse accounts, transactions and raw database tables, check validation findings, and export to CSV, TSV, Excel, JSON, QIF or Honey Ledger. Source files are never modified.

Open a file in the desktop app, or use the CLI:

```sh
hb-sunrise -dry-run backup.mbf
hb-sunrise -f csv,xlsx -o ./exported backup.mbf
```

Investment activity and certain incomplete records are excluded and reported. Password-protected files and Money 2000 or earlier are unsupported.

[Build guide](docs/BUILDING_HB_SUNRISE.md) | [File format](docs/MONEY_FILE_FORMAT.md) | [Original releases](https://github.com/HoneyBadgerUniverseLLC/HB_SunRise/releases) | [License](LICENSE)

[Honey Ledger](../../README.md)
