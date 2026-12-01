#!/usr/bin/env python3
"""Standalone IMAP end-to-end smoke test for MailDatos (Phase 4).

Exercises the exit criteria from docs/API.md ("Phase 4 additions (IMAP)"):
LOGIN, LIST, SELECT, APPEND, FETCH, STORE \\Seen, SEARCH, MOVE, EXPUNGE,
against a live server. Python 3 stdlib only, no pip dependencies.
"""

import argparse
import email.policy
import email.utils
import imaplib
import os
import re
import ssl
import sys
import time
from email.message import EmailMessage

REQUIRED_FOLDERS = {"inbox", "sent", "drafts", "trash", "junk"}
TOTAL_STEPS = 12

LIST_LINE_RE = re.compile(r'^\(([^)]*)\)\s+"?([^"\s]*)"?\s+(.*)$')


class StepFailure(Exception):
    """Raised for an assertion failure inside a step (as opposed to a raw
    imaplib/protocol exception); both are reported the same way."""


def parse_args():
    p = argparse.ArgumentParser(description="MailDatos IMAP smoke test")
    p.add_argument("--host", default=os.environ.get("MD_HOST", "localhost"))
    p.add_argument("--imap-port", type=int,
                    default=int(os.environ.get("MD_IMAP_PORT", "2993")))
    p.add_argument("--user", default=os.environ.get("MD_IMAP_USER"),
                    help="full mailbox address (env MD_IMAP_USER)")
    p.add_argument("--password", default=os.environ.get("MD_IMAP_PASS"),
                    help="mailbox password (env MD_IMAP_PASS)")
    p.add_argument("--tls", action="store_true",
                    help="use IMAP4_SSL instead of plaintext IMAP4")
    p.add_argument("--insecure", action="store_true",
                    help="with --tls, skip certificate verification")
    p.add_argument("--stamp", default=None,
                    help="unique token for this run's test message subject "
                         "(default: derived from current time)")
    p.add_argument("--verbose", action="store_true",
                    help="enable raw imaplib protocol debug output")
    args = p.parse_args()
    if not args.user or not args.password:
        p.error("--user/--password (or MD_IMAP_USER/MD_IMAP_PASS) are required")
    return args


def connect(args):
    if args.tls:
        ctx = ssl.create_default_context()
        if args.insecure:
            ctx.check_hostname = False
            ctx.verify_mode = ssl.CERT_NONE
        return imaplib.IMAP4_SSL(args.host, args.imap_port, ssl_context=ctx)
    return imaplib.IMAP4(args.host, args.imap_port)


def check(ok, message):
    if not ok:
        raise StepFailure(message)


def run_step(results, name, func):
    try:
        detail = func()
        results.append((name, True))
        suffix = f": {detail}" if detail else ""
        print(f"[ok] {name}{suffix}")
        return True, detail
    except Exception as exc:  # noqa: BLE001 - deliberately broad, this is a harness
        results.append((name, False))
        print(f"[FAIL] {name}: {exc}")
        return False, None


def parse_list_name(line):
    if isinstance(line, bytes):
        line = line.decode("utf-8", errors="replace")
    m = LIST_LINE_RE.match(line)
    if not m:
        return None
    name = m.group(3).strip()
    if name.startswith('"') and name.endswith('"'):
        name = name[1:-1]
    return name


def get_capabilities(conn):
    try:
        typ, data = conn.capability()
        if typ == "OK" and data and data[0]:
            raw = data[0]
            if isinstance(raw, bytes):
                raw = raw.decode("utf-8", errors="replace")
            return {tok.upper() for tok in raw.split()}
    except Exception:
        pass
    return {tok.decode().upper() if isinstance(tok, bytes) else tok.upper()
            for tok in getattr(conn, "capabilities", ())}


def build_message(token, user):
    msg = EmailMessage(policy=email.policy.SMTP)
    msg["From"] = f"imap-smoke-test@{user.split('@')[-1]}"
    msg["To"] = user
    msg["Subject"] = f"IMAP Smoke Test {token}"
    msg["Date"] = email.utils.formatdate(localtime=True)
    msg["Message-ID"] = email.utils.make_msgid()
    msg.set_content(f"This is an automated IMAP smoke-test message. token={token}\r\n")
    return msg.as_bytes()


def uid_search(conn, token):
    typ, data = conn.uid("SEARCH", "SUBJECT", f'"{token}"')
    check(typ == "OK", f"UID SEARCH failed: {typ} {data}")
    raw = data[0]
    if isinstance(raw, bytes):
        raw = raw.decode("utf-8", errors="replace")
    return raw.split()


def main():
    args = parse_args()
    if args.verbose:
        imaplib.Debug = 4

    stamp = args.stamp if args.stamp is not None else str(int(time.time()))
    token = f"md-smoke-{stamp}"

    results = []
    state = {}

    # 1. login-bad: wrong password must be rejected, on its own connection.
    def step_login_bad():
        conn = connect(args)
        try:
            typ, data = conn.login(args.user, args.password + "WRONG")
            check(typ != "OK", f"login with bad password unexpectedly succeeded: {data}")
        except imaplib.IMAP4.error:
            pass  # expected rejection
        finally:
            try:
                conn.shutdown()
            except Exception:
                pass

    run_step(results, "login-bad", step_login_bad)

    # 2. login: real credentials on the connection used for the rest of the run.
    def step_login():
        conn = connect(args)
        typ, data = conn.login(args.user, args.password)
        check(typ == "OK", f"login failed: {typ} {data}")
        state["conn"] = conn

    ok, _ = run_step(results, "login", step_login)
    conn = state.get("conn")

    # 3. list: expect the standard folder set (case-insensitive).
    def step_list():
        typ, data = conn.list('""', "*")
        check(typ == "OK", f"LIST failed: {typ} {data}")
        names = {parse_list_name(line) for line in data if line}
        names = {n.lower() for n in names if n}
        missing = REQUIRED_FOLDERS - names
        check(not missing, f"missing required folders: {sorted(missing)}")
        return f"found {sorted(names)}"

    run_step(results, "list", step_list)

    # 4. select: SELECT INBOX, record EXISTS.
    def step_select():
        typ, data = conn.select("INBOX")
        check(typ == "OK", f"SELECT INBOX failed: {typ} {data}")
        exists = int(data[0])
        state["exists_before"] = exists
        return f"EXISTS={exists}"

    run_step(results, "select", step_select)

    # 5. append: add a small unique message to INBOX.
    def step_append():
        raw = build_message(token, args.user)
        typ, data = conn.append("INBOX", None, None, raw)
        check(typ == "OK", f"APPEND failed: {typ} {data}")

    run_step(results, "append", step_append)

    # 6. select-recount: EXISTS should have grown by exactly one.
    def step_select_recount():
        typ, data = conn.select("INBOX")
        check(typ == "OK", f"re-SELECT INBOX failed: {typ} {data}")
        exists = int(data[0])
        before = state.get("exists_before")
        check(before is not None, "no baseline EXISTS count from earlier step")
        check(exists == before + 1,
              f"EXISTS did not increase by 1 (before={before}, after={exists})")
        return f"EXISTS={exists}"

    run_step(results, "select-recount", step_select_recount)

    # 7. search: find the appended message by its unique subject token.
    def step_search():
        uids = uid_search(conn, token)
        check(len(uids) == 1, f"expected exactly one UID, got {uids}")
        state["uid"] = uids[0]
        return f"uid={uids[0]}"

    run_step(results, "search", step_search)

    # 8. fetch: flags, size, and body of the message.
    def step_fetch():
        uid = state.get("uid")
        check(uid is not None, "no UID from search step")
        typ, data = conn.uid("FETCH", uid, "(FLAGS RFC822.SIZE BODY[])")
        check(typ == "OK", f"UID FETCH failed: {typ} {data}")
        header, body = None, b""
        for part in data:
            if isinstance(part, tuple):
                header, body = part
                break
        check(header is not None, f"no literal in FETCH response: {data}")
        header_s = header.decode("utf-8", errors="replace") if isinstance(header, bytes) else header
        size_m = re.search(r"RFC822\.SIZE (\d+)", header_s)
        check(size_m is not None and int(size_m.group(1)) > 0,
              f"RFC822.SIZE missing or zero in: {header_s}")
        body_s = body.decode("utf-8", errors="replace") if isinstance(body, bytes) else body
        check(token in body_s, "token not found in fetched BODY[]")
        return f"size={size_m.group(1)}"

    run_step(results, "fetch", step_fetch)

    # 9. store-seen: set \Seen and verify it stuck.
    def step_store_seen():
        uid = state.get("uid")
        check(uid is not None, "no UID from search step")
        typ, data = conn.uid("STORE", uid, "+FLAGS", "(\\Seen)")
        check(typ == "OK", f"UID STORE +FLAGS failed: {typ} {data}")
        typ, data = conn.uid("FETCH", uid, "(FLAGS)")
        check(typ == "OK", f"UID FETCH FLAGS failed: {typ} {data}")
        joined = " ".join(
            (d if isinstance(d, str) else d.decode("utf-8", errors="replace"))
            for d in data if d
        )
        check("\\Seen" in joined, f"\\Seen not present after STORE: {joined}")

    run_step(results, "store-seen", step_store_seen)

    # 10. move: prefer native MOVE, fall back to COPY + \Deleted + EXPUNGE.
    def step_move():
        uid = state.get("uid")
        check(uid is not None, "no UID from search step")
        caps = get_capabilities(conn)
        used_fallback = False
        copy_ok = False

        if "MOVE" in caps:
            typ, data = conn.uid("MOVE", uid, "Trash")
            check(typ == "OK", f"UID MOVE failed: {typ} {data}")
        else:
            used_fallback = True
            typ, data = conn.uid("COPY", uid, "Trash")
            copy_ok = (typ == "OK")
            check(copy_ok, f"UID COPY (fallback) failed: {typ} {data}")
            typ, data = conn.uid("STORE", uid, "+FLAGS", "(\\Deleted)")
            check(typ == "OK", f"UID STORE \\Deleted (fallback) failed: {typ} {data}")
            typ, data = conn.expunge()
            check(typ == "OK", f"EXPUNGE (fallback) failed: {typ} {data}")

        # verify gone from INBOX
        typ, data = conn.select("INBOX")
        check(typ == "OK", f"re-SELECT INBOX (post-move) failed: {typ} {data}")
        remaining = uid_search(conn, token)
        check(not remaining, f"message still present in INBOX after move: {remaining}")

        # verify present in Trash
        typ, data = conn.select("Trash")
        check(typ == "OK", f"SELECT Trash failed: {typ} {data}")
        trash_uids = uid_search(conn, token)
        check(len(trash_uids) == 1, f"expected exactly one UID in Trash, got {trash_uids}")
        state["trash_uid"] = trash_uids[0]

        path = "MOVE" if not used_fallback else "COPY+STORE+EXPUNGE fallback"
        return f"path={path}"

    run_step(results, "move", step_move)

    # 11. expunge-clean: remove the test message from Trash, leave no residue.
    def step_expunge_clean():
        trash_uid = state.get("trash_uid")
        check(trash_uid is not None, "no Trash UID from move step")
        typ, data = conn.select("Trash")
        check(typ == "OK", f"SELECT Trash failed: {typ} {data}")
        typ, data = conn.uid("STORE", trash_uid, "+FLAGS", "(\\Deleted)")
        check(typ == "OK", f"UID STORE \\Deleted (cleanup) failed: {typ} {data}")
        typ, data = conn.expunge()
        check(typ == "OK", f"EXPUNGE (cleanup) failed: {typ} {data}")
        remaining = uid_search(conn, token)
        check(not remaining, f"message still present in Trash after cleanup: {remaining}")

    run_step(results, "expunge-clean", step_expunge_clean)

    # 12. logout
    def step_logout():
        typ, data = conn.logout()
        check(typ in ("OK", "BYE"), f"LOGOUT failed: {typ} {data}")

    run_step(results, "logout", step_logout)

    passed = sum(1 for _, ok in results if ok)
    total = len(results)
    if passed == total:
        print(f"PASSED {passed}/{TOTAL_STEPS}")
        sys.exit(0)
    else:
        print(f"FAILED {total - passed} of {TOTAL_STEPS}")
        sys.exit(1)


if __name__ == "__main__":
    main()
