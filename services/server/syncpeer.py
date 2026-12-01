# A single SSH session confines file operations to one configured directory.
import hashlib
import json
import os
import stat
import sys
import uuid
from contextlib import contextmanager

READ_DIR = os.O_DIRECTORY | os.O_NOFOLLOW | os.O_RDONLY
src, dst = sys.stdin.buffer, sys.stdout.buffer
reserved = ".ybub-transfer-"

def reply(**data):
    dst.write(json.dumps(data, ensure_ascii=True).encode() + b"\n")
    dst.flush()

@contextmanager
def directory(base, parts):
    fd = os.dup(base)
    try:
        for part in parts:
            new = os.open(part, READ_DIR, dir_fd=fd)
            os.close(fd)
            fd = new
        yield fd
    finally:
        os.close(fd)

def parts(name):
    result = name.split("/")
    if any(p in ("", ".", "..", ".DS_Store") or p.startswith(reserved) or "\\" in p for p in result):
        raise ValueError("无效相对路径")
    return result

def regular(fd, name):
    f = os.open(name, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=fd)
    if not stat.S_ISREG(os.fstat(f).st_mode):
        os.close(f)
        raise ValueError("目录内含特殊文件")
    return os.fdopen(f, "rb")

def fingerprint(fd, name):
    with regular(fd, name) as f:
        digest = hashlib.sha256()
        size = 0
        for chunk in iter(lambda: f.read(262144), b""):
            digest.update(chunk)
            size += len(chunk)
    return size, digest.hexdigest()

def stamp(st):
    return f"{st.st_dev}:{st.st_ino}:{st.st_ctime_ns}:{st.st_mtime_ns}"

def metadata(fd, parent, entries, signature):
    for name in sorted(os.listdir(fd)):
        if name == ".DS_Store" or name.startswith(reserved):
            continue
        parts(name)
        rel = parent + name
        st = os.stat(name, dir_fd=fd, follow_symlinks=False)
        if stat.S_ISDIR(st.st_mode):
            item = {"path": rel, "dir": True}
        elif stat.S_ISREG(st.st_mode):
            item = {"path": rel, "bytes": st.st_size, "stamp": stamp(st)}
        else:
            raise ValueError("目录包含符号链接或特殊文件：" + rel)
        if len(entries) >= 200000:
            raise ValueError("同步目录超过 200000 项")
        entries.append(item)
        signature.update(json.dumps(item, separators=(",", ":")).encode() + b"\n")
        if item.get("dir"):
            with directory(fd, [name]) as child:
                metadata(child, rel + "/", entries, signature)

def hash_entry(root, item):
    names = parts(item["path"])
    with directory(root, names[:-1]) as parent:
        with regular(parent, names[-1]) as f:
            before = os.fstat(f.fileno())
            if stamp(before) != item["stamp"] or before.st_size != item["bytes"]:
                raise ValueError("远端文件在扫描期间变化，请重新检查")
            h = hashlib.sha256()
            for chunk in iter(lambda: f.read(262144), b""):
                h.update(chunk)
        after = os.stat(names[-1], dir_fd=parent, follow_symlinks=False)
        if stamp(after) != item["stamp"] or after.st_size != item["bytes"]:
            raise ValueError("远端文件在扫描期间变化，请重新检查")
        item["hash"] = h.hexdigest()

def emit_entry(item):
    # Buffered rows travel together; the final acknowledgement flushes the scan.
    dst.write(json.dumps(item, separators=(",", ":")).encode() + b"\n")

def scan(root, request):
    entries = []
    signature = hashlib.sha256()
    metadata(root, "", entries, signature)
    token = signature.hexdigest()
    if not request["full"] and request["signature"] == token:
        reply(ok=True, same=True, signature=token)
        return
    for item in entries:
        if request["full"] and not item.get("dir"):
            hash_entry(root, item)
        emit_entry(item)
    reply(ok=True, signature=token)

def put(fd, name, request):
    tmp = reserved + uuid.uuid4().hex
    handle = os.open(tmp, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600, dir_fd=fd)
    try:
        with os.fdopen(handle, "wb") as f:
            reply(ok=True)
            size = request["bytes"]
            digest = hashlib.sha256()
            while size:
                chunk = src.read(min(size, 262144))
                if not chunk:
                    raise EOFError()
                size -= len(chunk)
                digest.update(chunk)
                f.write(chunk)
            f.flush()
            if digest.hexdigest() != request["hash"]:
                raise ValueError("源文件在传输期间发生变化")
            if request.get("before"):
                if fingerprint(fd, name)[1] != request["before"]:
                    raise ValueError("目标内容已变化，请重新预览")
                existing = os.stat(name, dir_fd=fd, follow_symlinks=False)
                staged = os.fstat(f.fileno())
                if (staged.st_uid, staged.st_gid) != (existing.st_uid, existing.st_gid):
                    os.fchown(f.fileno(), existing.st_uid, existing.st_gid)
                mode = existing.st_mode & 0o777
            else:
                mode = 0o644 & ~PROCESS_UMASK
            os.fchmod(f.fileno(), mode)
            os.fsync(f.fileno())
        if request.get("before"):
            os.replace(tmp, name, src_dir_fd=fd, dst_dir_fd=fd)
        else:
            os.link(tmp, name, src_dir_fd=fd, dst_dir_fd=fd, follow_symlinks=False)
        os.fsync(fd)
    finally:
        try:
            os.unlink(tmp, dir_fd=fd)
        except FileNotFoundError:
            pass

def serve(root):
    for line in src:
        r = json.loads(line)
        op = r["op"]
        if op == "scan":
            scan(root, r)
            continue
        elif op == "hash":
            for item in r["files"]:
                hash_entry(root, item)
                emit_entry(item)
        else:
            names = parts(r["path"])
            with directory(root, names[:-1]) as fd:
                name = names[-1]
                if op == "mkdir":
                    os.mkdir(name, 0o755 & ~PROCESS_UMASK, dir_fd=fd)
                elif op == "put":
                    put(fd, name, r)
                elif op == "get":
                    with regular(fd, name) as f:
                        if os.fstat(f.fileno()).st_size != r["bytes"]:
                            raise ValueError("源文件已变化")
                        reply(ok=True)
                        left = r["bytes"]
                        while left:
                            chunk = f.read(min(left, 262144))
                            if not chunk:
                                return
                            dst.write(chunk)
                            left -= len(chunk)
                        dst.flush()
                    continue
                else:
                    raise ValueError("未知的同步操作")
        reply(ok=True)

if __name__ == "__main__":
    PROCESS_UMASK = os.umask(0o077)
    absolute = json.loads(src.readline())
    if not absolute.startswith("/") or os.path.normpath(absolute) != absolute or absolute == "/":
        raise ValueError("无效同步目录")
    try:
        base = os.open("/", READ_DIR)
        with directory(base, parts(absolute[1:])) as root:
            serve(root)
    except (OSError, ValueError, EOFError) as e:
        reply(error=str(e) or "传输中断")
        sys.exit(1)
