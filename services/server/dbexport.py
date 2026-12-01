# Executed over the authenticated SSH channel. Stdout is a framed archive stream.
from contextlib import closing
import hashlib
import os
import pathlib
import shutil
import sqlite3
import subprocess
import sys
import tempfile

def docker(*args, **kwargs):
    return subprocess.run(["docker", *args], check=True, stderr=subprocess.DEVNULL, **kwargs)

def postgres_archive(cid, database, archive):
    # The container's normal local-socket authentication keeps passwords out of the transport.
    role_command = 'exec pg_dump -w --format=custom --lock-wait-timeout=15s -h /var/run/postgresql -U "${POSTGRES_USER:-postgres}" --dbname="$1"'
    with archive.open("xb") as output:
        docker("exec", "--user", "postgres", cid, "sh", "-c", role_command, "pg_dump", database, stdout=output)
    with archive.open("rb") as source:
        docker("exec", "-i", "--user", "postgres", cid, "pg_restore", "--exit-on-error",
               "--file=/dev/null", stdin=source, stdout=subprocess.DEVNULL)

def vault_archive(cid, archive):
    # Resolve only the declared Vaultwarden /data mount; never traverse unrelated mounts.
    query = '{{range .Mounts}}{{if eq .Destination "/data"}}{{println .Source}}{{end}}{{end}}'
    mounts = docker("inspect", "--format", query, cid, stdout=subprocess.PIPE, text=True).stdout.strip().splitlines()
    if len(mounts) != 1:
        raise ValueError("missing vault mount")
    directory = pathlib.Path(mounts[0]).resolve(strict=True)
    source = directory / "db.sqlite3"
    if source.is_symlink() or not source.is_file():
        raise ValueError("unexpected vault database")
    with closing(sqlite3.connect(source.as_uri() + "?mode=ro", uri=True)) as live:
        with closing(sqlite3.connect(archive)) as backup:
            live.backup(backup, pages=256, sleep=0.1)
            if backup.execute("PRAGMA integrity_check").fetchall() != [("ok",)]:
                raise ValueError("invalid SQLite snapshot")

def main():
    project, service, engine, name = sys.argv[1:]
    ids = docker("ps", "--filter", "label=com.docker.compose.project=" + project,
                 "--filter", "label=com.docker.compose.service=" + service,
                 "--format", "{{.ID}}", stdout=subprocess.PIPE, text=True).stdout.split()
    if len(ids) != 1:
        return 10
    os.umask(0o077)
    with tempfile.TemporaryDirectory(prefix="ybub-db-") as staging:
        archive = pathlib.Path(staging) / "archive"
        if engine == "postgresql":
            postgres_archive(ids[0], name, archive)
        elif engine == "vaultwarden-sqlite":
            vault_archive(ids[0], archive)
        else:
            return 11
        with archive.open("rb") as data:
            size = os.fstat(data.fileno()).st_size
            digest = hashlib.sha256()
            for chunk in iter(lambda: data.read(1024*1024), b""):
                digest.update(chunk)
            if not size:
                return 12
            data.seek(0)
            archive.unlink()
            out = sys.stdout.buffer
            out.write(("YBUB1 %d %s\n" % (size, digest.hexdigest())).encode("ascii"))
            shutil.copyfileobj(data, out, length=1024*1024)
            out.flush()
    return 0

if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, ValueError, sqlite3.Error, subprocess.SubprocessError):
        # Database diagnostics can contain row data or connection details.
        sys.exit(13)
