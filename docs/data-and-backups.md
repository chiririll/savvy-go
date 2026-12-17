# Data and Backups

## Data directory

Everything lives in one directory: `/data` in Docker, `/var/lib/savvy-go` for the packages, `./savvy-data` from source. Back up or move it to move the whole instance.

```
server.sqlite          users, sessions, spaces, members, server settings
spaces/<id>.sqlite     one database per space
keys/server.ed25519    server signing key
backups/               backups made from the UI
uploads/               uploaded files (imports)
```

### Signing key

The server signs backups with `keys/server.ed25519`, created on first start. Only a server backup includes it. Transfers between spaces are signed by the spaces' own keys instead, see [Spaces](spaces.md#linked-spaces-and-transfers).

> [!IMPORTANT]
> Keep the key with the data. If it is missing while the data has its signatures, Savvy refuses to start instead of creating a new key. Put the file back to continue.

In **Administration → Security**, server admins can see the public key, rotate it (old signatures stay valid) and trust another server's key. Trusting a key matters for backups made by another server and for transfers from v1.0 that have not been signed again.

## Backups in the app

- **Space → Backups** (space admins): create, download and restore backups of the space, or import one as a new space. The server admin sets how many are kept.
- **Administration → System backups** (server admins): back up and restore the whole server, including the signing key.
- **Administration → Spaces**: a deleted space leaves a final backup here.

Files are named `<what>-<date>.savvy.zip`, with the date in UTC:

| File | Is |
|------|----|
| `srv-20261114-153000.savvy.zip` | the server |
| `family-budget-20261114-153000.savvy.zip` | a space, its name in Latin letters |
| `family-budget-deleted-….savvy.zip` | the final backup of a deleted space |
| `upload-….savvy.zip` | an uploaded file |

The space name is only a hint; the backup itself knows which space it belongs to. Older backups keep their names.

When restoring:

- A backup not made by this server shows as *not signed by this server*, but can still be restored.
- Only known tables and columns are copied into a fresh database. Anything extra in the file is dropped.
- A space backup restores only over its own space; otherwise import it as a new space. Backups over the space quota are rejected.
- Transfers with linked spaces that changed since the backup come back as pending, see [Spaces](spaces.md#linked-spaces-and-transfers).
- A restored space in a sync group may differ from the rest of the group. They are brought back together at the next server start, see [Spaces](spaces.md#shared-categories-and-tags).

### Backup before an upgrade

When a newer version has database migrations to apply, Savvy first makes a server backup of the data as it is, then migrates. The backup appears in **Administration → System backups** with the note *Before migration*, and the file is in `backups/server/`. Its manifest records the *new* app version, which made it; the data inside is of the version before.

- A new install, or data already up to date, makes no backup.
- **Repeated starts** after a failed migration (a service manager does this) reuse the same backup, as long as no database file was written since. The note names the pending migrations (*Before migration bb19a7f7f41c*). If you ran an older version in between and added data, the next attempt makes a new backup.
- **If the backup cannot be written**, Savvy refuses to start with `backup failed, the data is not migrated` and changes nothing. Free space or fix the permissions of `backups/` and start again.

To roll back:

1. Stop Savvy.
2. Unpack the zip into the data directory (`server.sqlite`, `spaces/*.sqlite`, `keys/server.ed25519`).
3. Delete the old `*.sqlite-wal` and `*.sqlite-shm` files next to them.
4. Start the previous version.

Anything written after the upgrade is lost. If the new version still runs, you can instead restore the backup in **Administration → System backups**, but then the newer version migrates it again.

### Restoring on first run

A new server with no users can be filled from a server backup instead of creating an admin. This is how you move to another server.

On the [first-run page](deployment.md#first-run) enter the bootstrap password, upload the backup and, for a database of the Laravel version, its `APP_KEY`. Everything in the backup replaces the empty server (users, spaces, settings and the signing key), all sessions are dropped, and you sign in with an account from the backup.

If the restore fails, nothing changes and the password stays valid. Once the server has a user, this option is gone; use **Administration → System backups**.

## Manual backups

> [!WARNING]
> Databases use WAL mode: recent writes may still be in `*.sqlite-wal` files. Copying files of a running instance can lose data. Use in-app backups, or stop Savvy first.

Docker:

```bash
docker compose down
docker run --rm -v savvy-go-data:/data -v "$PWD":/out alpine tar -C /data -czf /out/savvy-$(date +%Y%m%d).tar.gz .
docker compose up -d
```

Debian package:

```bash
sudo systemctl stop savvy-go
sudo tar -C /var/lib/savvy-go -czf savvy-go-$(date +%Y%m%d).tar.gz .
sudo systemctl start savvy-go
```

To restore: stop Savvy, replace the data directory contents with the archive, start it.

## Upgrading from the Laravel version

A database of the Laravel version is a bare `.sqlite` file. Upload it in a backup dialog: Savvy upgrades it to the current format and saves **only the upgraded version**, as a backup. Keep your own copy of the original.

Nothing live changes until you restore that backup, like any other. You choose what to upgrade it for:

| Upgrade for | Result |
|-----------|--------|
| **Administration → System backups** (server admins) | a server backup with the old users, spaces and settings |
| **Space → Backups** (space admins) | a backup of the current space with the old finances. Restoring it replaces the space's data. Users are not imported |
| As a new space | a new space with the old finances, made at once, with you as its admin. Users are not imported |

The server upgrade asks for the old `APP_KEY` (from the `.env` of the Laravel install), which decrypts the two-factor secrets. Without it, two-factor sign-in is switched off for the users who had it; they sign in with their password and set it up again.

If the upgrade fails (for example the file is older than the supported Laravel version), nothing is saved.

Roles map as:

| Old role     | Server role | Space role |
|--------------|-------------|------------|
| `admin`      | admin       | admin      |
| `read-write` | user        | editor     |
| `read-only`  | user        | viewer     |
