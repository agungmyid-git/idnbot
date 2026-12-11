## IDNBot compatibility policy

> Indonesian version: [KOMPATIBILITAS.md](../KOMPATIBILITAS.md)

The goal is simple: **updating IDNBot must never break existing data or
settings.** From v1.0, the rules below are a promise for the whole 1.x
series.

### Version numbers

`MAJOR.MINOR.PATCH` (see the [CHANGELOG](../../CHANGELOG.md)):

- **PATCH** — fixes; no format changes.
- **MINOR** — new features; old formats are still read and migrated
  automatically.
- **MAJOR** — incompatible changes are allowed, always with an automatic
  migration and a note in the CHANGELOG.

### What is protected

| Part | Format version | Rule |
|---|---|---|
| Database `idnbot.db` | `schema_version` (currently **21**) | Migrated forward automatically at start. A database from a **newer** IDNBot is refused (not opened) so it is not damaged. |
| Settings `idnbot.config.json` | `config_version` (currently **2**) | Old files are migrated automatically (v2: tokens and API keys are encrypted with the key in `idnbot.key`; an unencrypted `.bak` copy is deliberately not made — to go back to an older version use a `.zip` backup). A file from a newer version is refused and **never overwritten**. New optional fields do not raise the version. |
| `.zip` backups | `manifest.json` + database schema | Backups from older versions can always be restored. Backups from a newer version are refused at the check — before any data is replaced. |
| `IDNBOT_*` environment variables | — | Names and meanings do not change within a MAJOR version; deprecated ones are still read for at least one MINOR version with a warning in the log. |
| API `/api/v1` | — | Existing endpoints and JSON fields are not removed or changed in meaning within 1.x; new fields may be added. |
| `SKILL.md` skills | — | The `name`, `description`, `triggers`, `tools` front matter stays supported; unknown keys are ignored. |

### Downgrading

Going back to an older version with data from a newer one is **not
supported** — the older IDNBot refuses to start with a clear message. Instead,
restore a backup made by that older version (every restore and update is
preceded by a safety backup).

### For developers

- Changing a database table: add a `migrateVN` step in
  `internal/store/store.go` and raise `LatestSchema`.
- Changing the meaning or shape of a settings field: raise `ConfigVersion` and
  add a step in `migrateFile` (`internal/config/file.go`).
- Adding an error message for the dashboard: add its translation in
  `internal/i18n/catalog.go` — `TestCoverage` fails if you forget.
