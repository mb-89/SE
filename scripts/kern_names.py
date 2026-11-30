# se:template se/python-module 1.0.0
"""Read names from the core that runs in a checkout, live, and call it: SE's one door to the core.

The core's standing file (`<checkout>/.se/.runtime/standing.json`, kern's README "The host")
names its bus and the client user's password; each name is one `get.<name>` on that bus, and each
call one request on its subject, through kern's Python SDK (`python/kern` in the clone se.toml
pins, se_modules.py `kern_dir`; standard library only). Where no core runs, or it does not answer
within the wait, the door answers None, and every caller falls back to its own path:
`fleet-check` to its own reads, the guidance record (`se_guidance.py`, the core's
`call.core.guidance`) to its file. The greeting reads the same names in Go (components/start
`CoreWork`).

SE's components that write the names the greeting reads, `fleet/findings` and `retro-due/due`, are
SE's Go components (components/README.md).
"""

from __future__ import annotations

import json
import sys
from collections.abc import Callable
from pathlib import Path

SE_ROOT = Path(__file__).resolve().parents[1]
STANDING = Path(".se") / ".runtime" / "standing.json"
WAIT = 0.3  # seconds for the connection and for each name: well within the greeting's 10 s budget


def connected(root: Path | None, wait: float, use: Callable) -> object | None:
    """What `use(peer, subject, error)` answers on a connection to the core in the checkout at
    `root`, with kern's `subject` and the SDK's errors; None where no core runs there, or it does
    not answer within `wait`."""
    if root is None:
        return None
    try:
        standing = json.loads((root / STANDING).read_text(encoding="utf-8"))
        url, password = standing["bus"], standing["users"]["client"]
    except (OSError, ValueError, KeyError, TypeError):
        return None
    from se_modules import kern_dir

    if str(kern_dir(SE_ROOT) / "python") not in sys.path:
        sys.path.insert(0, str(kern_dir(SE_ROOT) / "python"))
    try:
        from kern.nats import NatsError, Peer
        from kern.subjects import subject
    except ImportError:
        return None
    try:
        peer = Peer(url, "client", password, name="se", timeout=wait)
    except (OSError, NatsError):
        return None
    try:
        return use(peer, subject, NatsError)
    except (OSError, NatsError, ValueError):
        return None
    finally:
        peer.close()


def read(root: Path | None, names: list[str], wait: float = WAIT) -> dict[str, object] | None:
    """Each of `names` as the core in the checkout at `root` holds it; None where no core runs
    there, it does not answer, or it provides none of them (a core that carries no such
    component answers an error, one that has not computed it the built-in value)."""

    def got(peer, subject, _error) -> dict[str, object]:
        found: dict[str, object] = {}
        for name in names:
            answer = peer.request("get." + subject(name), {"name": name}, timeout=wait).json() or {}
            if answer.get("provided") and not answer.get("error"):
                found[name] = answer.get("value")
        return found

    return connected(root, wait, got) or None


def call(root: Path | None, subject: str, body: dict, wait: float = WAIT) -> dict | None:
    """The core's answer to `body` on `subject` (such as `call.core.guidance`), in the checkout at
    `root`; None where no core runs there or it does not answer. An answer that refuses carries
    its `error`, which the caller reads."""

    def asked(peer, _subject, _error) -> dict | None:
        answer = peer.request(subject, body, timeout=wait).json()
        return answer if isinstance(answer, dict) else None

    return connected(root, wait, asked)
