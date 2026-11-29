# se:template se/python-module 1.0.0
"""Read names from the core that runs in a checkout, live: SE's one reader of a kern name.

The core's standing file (`<checkout>/.se/.runtime/standing.json`, kern's README "The host")
names its bus and the client user's password; each name is one `get.<name>` on that bus, through
kern's Python SDK (`python/kern` in the clone se.toml pins, se_modules.py `kern_dir`; standard library only). Where no core runs, or it does not
answer within the wait, the reader answers None, and every caller falls back to its own path:
`fleet-check` to its own reads. The greeting reads the same names in Go (components/start
`CoreWork`).

SE's components that write the names the greeting reads, `fleet/findings` and `retro-due/due`, are
SE's Go components (components/README.md).
"""

from __future__ import annotations

import json
import sys
from pathlib import Path

SE_ROOT = Path(__file__).resolve().parents[1]
STANDING = Path(".se") / ".runtime" / "standing.json"
WAIT = 0.3  # seconds for the connection and for each name: well within the greeting's 10 s budget


def read(root: Path | None, names: list[str], wait: float = WAIT) -> dict[str, object] | None:
    """Each of `names` as the core in the checkout at `root` holds it; None where no core runs
    there, it does not answer, or it provides none of them (a core that carries no such
    component answers an error, one that has not computed it the built-in value)."""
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
    found: dict[str, object] = {}
    try:
        for name in names:
            answer = peer.request("get." + subject(name), {"name": name}, timeout=wait).json() or {}
            if answer.get("provided") and not answer.get("error"):
                found[name] = answer.get("value")
    except (OSError, NatsError, ValueError):
        return None
    finally:
        peer.close()
    return found or None
