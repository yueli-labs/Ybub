# The authenticated client sends the commit marker only after reading the entire age stream.
from contextlib import closing
import hashlib
import os
import pathlib
import sqlite3
import struct
import subprocess
import sys
import tempfile

def docker(*args, **kwargs):
    return subprocess.run(["docker", *args], check=True, stderr=subprocess.DEVNULL, **kwargs)

def exact(stream, size):
    data = stream.read(size)
    if len(data) != size:
        raise ValueError("incomplete transfer")
    return data

def receive(archive):
    s = sys.stdin.buffer
    digest = hashlib.sha256()
    with archive.open("xb") as f:
        while True:
            n = struct.unpack(">I", exact(s, 4))[0]
            if n == 0:
                break
            if n > 262144:
                raise ValueError("invalid frame")
            block = exact(s, n)
            digest.update(block)
            f.write(block)
    if digest.digest() != exact(s, 32) or s.read(1):
        raise ValueError("invalid commit marker")

def postgres(cid, db, archive):
    with archive.open("rb") as f:
        # Limit --list output to the database header while still draining the pipe.
        with subprocess.Popen(["docker","exec","-i","--user","postgres",cid,"pg_restore","--list"],
                              stdin=f,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL) as proc:
            names = []
            for line in proc.stdout:
                if line.startswith(b";     dbname: "):
                    names.append(line.partition(b": ")[2].strip().decode())
            if proc.wait() or names != [db]:
                raise ValueError("archive database mismatch")
    with archive.open("rb") as f:
        cmd = 'exec pg_restore -w --exit-on-error --single-transaction --clean --if-exists -h /var/run/postgresql -U "${POSTGRES_USER:-postgres}" --dbname="$1"'
        docker("exec","-i","--user","postgres","-e","PGOPTIONS=-c lock_timeout=15s",cid,"sh","-c",cmd,"pg_restore",db,
               stdin=f,stdout=subprocess.DEVNULL)

def vault(cid, archive):
    query = '{{range .Mounts}}{{if eq .Destination "/data"}}{{println .Source}}{{end}}{{end}}'
    paths = docker("inspect","--format",query,cid,stdout=subprocess.PIPE,text=True).stdout.strip().splitlines()
    if len(paths) != 1:
        raise ValueError("invalid vault mount")
    dest = pathlib.Path(paths[0]).resolve(strict=True) / "db.sqlite3"
    if dest.is_symlink() or not dest.is_file():
        raise ValueError("invalid live database")
    with closing(sqlite3.connect(archive.as_uri()+"?mode=ro&immutable=1",uri=True)) as src:
        if src.execute("PRAGMA integrity_check").fetchall() != [("ok",)]:
            raise ValueError("invalid SQLite backup")
        tables = {r[0] for r in src.execute("select name from sqlite_schema where type='table' and name in ('users','ciphers')")}
        if tables != {"users","ciphers"}:
            raise ValueError("not a Vaultwarden database")
        with closing(sqlite3.connect(dest.as_uri()+"?mode=rw",uri=True,timeout=15)) as live:
            # SQLite publishes the replacement in one write transaction, including on WAL databases.
            import time
            deadline = time.monotonic()+300
            def progress(status, remaining, total):
                if time.monotonic() > deadline:
                    raise TimeoutError("busy database")
            src.backup(live, pages=256, progress=progress, sleep=0.1)

def main():
    project, service, engine, db = sys.argv[1:]
    ids = docker("ps","--filter","label=com.docker.compose.project="+project,"--filter","label=com.docker.compose.service="+service,
                 "--format","{{.ID}}",stdout=subprocess.PIPE,text=True).stdout.split()
    if len(ids) != 1:
        return 10
    os.umask(0o077)
    with tempfile.TemporaryDirectory(prefix="ybub-restore-") as folder:
        archive = pathlib.Path(folder) / "archive"
        receive(archive)
        if engine == "postgresql":
            postgres(ids[0], db, archive)
        elif engine == "vaultwarden-sqlite" and db == "db.sqlite3":
            vault(ids[0], archive)
        else:
            return 11
    print("restored",flush=True)
    return 0

if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError,ValueError,sqlite3.Error,subprocess.SubprocessError):
        sys.exit(13)
