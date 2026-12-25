#!/usr/bin/env python3
"""Look up every catalog barcode on Open Food Facts and save front photos.

Open Food Facts allows about 15 product reads a minute from one address.
This script stays under that limit, can be stopped, and continues from
scripts/off-progress.jsonl on the next run.
"""

from __future__ import annotations

import json
import os
import signal
import socket
import threading
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PRODUCTS = ROOT / "public" / "products.json"
IMAGE_DIR = ROOT / "public" / "product-images"
INDEX_PATH = IMAGE_DIR / "index.json"
PROGRESS_PATH = ROOT / "scripts" / "off-progress.jsonl"
USER_AGENT = "LanzyMart/1.0 (https://ahmedal-naggar.github.io/LanzyMartOnlineShop/)"
# 14 reads a minute, under the published 15/minute product-read limit.
INTERVAL_SECONDS = 4.3
# A quiet connection can sit in poll past urllib's own timeout.
REQUEST_DEADLINE_SECONDS = 45
socket.setdefaulttimeout(REQUEST_DEADLINE_SECONDS)
# SIGALRM does not interrupt a stuck TLS read in this environment.
# A side thread exits the process so the outer watcher can resume.
STALL_SECONDS = 70
_heartbeat = time.monotonic()


def touch() -> None:
    global _heartbeat
    _heartbeat = time.monotonic()


def _watchdog() -> None:
    while True:
        time.sleep(5)
        if time.monotonic() - _heartbeat > STALL_SECONDS:
            print("request stalled; exiting so the run can resume", flush=True)
            os._exit(75)


def start_watchdog() -> None:
    threading.Thread(target=_watchdog, name="off-watchdog", daemon=True).start()


def load_barcodes() -> list[str]:
    products = json.loads(PRODUCTS.read_text(encoding="utf-8"))
    seen: set[str] = set()
    barcodes: list[str] = []
    for product in products:
        barcode = str(product.get("barcode") or "").strip()
        if not barcode or barcode in seen:
            continue
        seen.add(barcode)
        barcodes.append(barcode)
    return barcodes


def load_progress() -> dict[str, dict]:
    done: dict[str, dict] = {}
    if not PROGRESS_PATH.exists():
        return done
    for line in PROGRESS_PATH.read_text(encoding="utf-8").splitlines():
        if not line.strip():
            continue
        record = json.loads(line)
        done[record["barcode"]] = record
    return done


def append_progress(record: dict) -> None:
    PROGRESS_PATH.parent.mkdir(parents=True, exist_ok=True)
    with PROGRESS_PATH.open("a", encoding="utf-8") as handle:
        handle.write(json.dumps(record, ensure_ascii=False) + "\n")


def write_index(done: dict[str, dict]) -> None:
    images = {
        barcode: {
            "file": record["file"],
            "source": record["source"],
        }
        for barcode, record in sorted(done.items())
        if record.get("status") == "found" and record.get("file") and not rejected_barcode(barcode)
    }
    IMAGE_DIR.mkdir(parents=True, exist_ok=True)
    INDEX_PATH.write_text(json.dumps(images, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def api_get(url: str) -> tuple[int, bytes]:
    request = urllib.request.Request(
        url,
        headers={"User-Agent": USER_AGENT, "Accept": "application/json"},
    )
    try:
        with urllib.request.urlopen(request, timeout=40) as response:
            return response.status, response.read()
    except urllib.error.HTTPError as error:
        return error.code, error.read()


def download_image(url: str, destination: Path) -> None:
    request = urllib.request.Request(url, headers={"User-Agent": USER_AGENT})
    with urllib.request.urlopen(request, timeout=40) as response:
        destination.write_bytes(response.read())


# Codes this shop uses for a local item while Open Food Facts has a different product.
# 1234567890128 is GS1's example EAN-13 (local sugar).
# 1321412341239 is mosquito incense here and an unrelated OLIGO product there.
PLACEHOLDER_BARCODES = {"1234567890128", "1321412341239"}


def rejected_barcode(barcode: str) -> bool:
    """Skip codes that cannot be this shop's packaged food.

    Prefixes 978 and 979 are ISBN book codes. The catalog uses two of them
    for biscuits and ice cream, and Open Food Facts has other foods there.
    """
    code = barcode.strip()
    return code in PLACEHOLDER_BARCODES or code.startswith(("978", "979"))


def same_product_code(asked: str, returned: str) -> bool:
    """Accept the photo only when Open Food Facts returned this barcode.

    Short in-store codes such as 9191 can collide with an unrelated product
    whose code is the same digits padded out to 13. Real EAN and UPC values
    are at least 8 digits, and a leading-zero pad still refers to the same item.
    """
    asked = asked.strip()
    returned = returned.strip()
    if not asked.isdigit() or not returned.isdigit() or len(asked) < 8:
        return False
    return asked.lstrip("0") == returned.lstrip("0")


class RequestDeadline(Exception):
    """The Open Food Facts call stayed silent past the deadline."""


def _on_deadline(signum, frame) -> None:  # noqa: ARG001
    raise RequestDeadline()


def lookup_within_deadline(barcode: str) -> dict:
    signal.signal(signal.SIGALRM, _on_deadline)
    signal.alarm(REQUEST_DEADLINE_SECONDS)
    try:
        return lookup(barcode)
    finally:
        signal.alarm(0)


def lookup(barcode: str) -> dict:
    if rejected_barcode(barcode):
        return {"barcode": barcode, "status": "missing"}
    quoted = urllib.parse.quote(barcode, safe="")
    url = (
        "https://world.openfoodfacts.org/api/v2/product/"
        f"{quoted}?fields=code,image_front_small_url"
    )
    status, body = api_get(url)
    if status == 404:
        return {"barcode": barcode, "status": "missing"}
    if status == 429:
        return {"barcode": barcode, "status": "retry", "http": 429}
    if status != 200:
        return {"barcode": barcode, "status": "retry", "http": status}
    payload = json.loads(body.decode("utf-8", errors="replace"))
    if payload.get("status") != 1 or not same_product_code(barcode, str(payload.get("code") or "")):
        return {"barcode": barcode, "status": "missing"}
    image_url = str((payload.get("product") or {}).get("image_front_small_url") or "").strip()
    if not image_url:
        return {"barcode": barcode, "status": "missing"}
    filename = f"{barcode}.jpg"
    destination = IMAGE_DIR / filename
    IMAGE_DIR.mkdir(parents=True, exist_ok=True)
    # The API read and the photo download each have their own timeout.
    # Reset the stall clock between them so a slow pair is not treated as a hang.
    touch()
    download_image(image_url, destination)
    return {
        "barcode": barcode,
        "status": "found",
        "file": filename,
        "source": image_url,
    }


def main() -> None:
    touch()
    start_watchdog()
    barcodes = load_barcodes()
    done = load_progress()
    touch()
    print(f"barcodes {len(barcodes)} already recorded {len(done)}", flush=True)
    last_request = 0.0
    found = sum(1 for record in done.values() if record.get("status") == "found")
    for index, barcode in enumerate(barcodes, start=1):
        previous = done.get(barcode)
        if previous and previous.get("status") in {"found", "missing"}:
            continue
        wait = INTERVAL_SECONDS - (time.time() - last_request)
        if last_request and wait > 0:
            time.sleep(wait)
        last_request = time.time()
        touch()
        try:
            record = lookup_within_deadline(barcode)
        except Exception as error:  # noqa: BLE001 - keep the long run alive
            record = {"barcode": barcode, "status": "retry", "error": type(error).__name__}
        touch()
        if record["status"] == "retry":
            print(f"{index}/{len(barcodes)} {barcode} retry {record}", flush=True)
            time.sleep(30)
            continue
        append_progress(record)
        done[barcode] = record
        if record["status"] == "found":
            found += 1
            write_index(done)
        if index % 25 == 0 or record["status"] == "found":
            print(
                f"{index}/{len(barcodes)} {barcode} {record['status']} photos {found}",
                flush=True,
            )
    write_index(done)
    missing = sum(1 for record in done.values() if record.get("status") == "missing")
    print(f"done photos {found} missing {missing} recorded {len(done)}", flush=True)


if __name__ == "__main__":
    main()
