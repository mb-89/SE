"""Launcher for SlopCodeBench in the pilot's cloud container.

Run it with the SlopCodeBench checkout's interpreter, from that checkout:

    uv run python /path/to/se/bench/scb/harness/run_scb.py run --agent ... --problem ...

It does three things before it hands over to `slop-code`:
1. It copies the scb_adapter agent package into the checkout and imports it (registration).
2. It builds Docker images with the Docker CLI, on the host network, with the proxy's CA bundle installed in the
   first layer. The harness's own build uses the bridge network and cannot reach the proxy.
3. Nothing else: the harness code stays as it is.
"""

from __future__ import annotations

import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
CA = os.environ.get("SCB_CA_BUNDLE", "/root/.ccr/ca-bundle.crt")


def install_agent() -> None:
    import slop_code.agent_runner.agents as agents_pkg

    dest = Path(agents_pkg.__file__).parent / "scb_adapter"
    shutil.copytree(HERE / "scb_adapter", dest, dirs_exist_ok=True)


def patch_build() -> None:
    from slop_code.execution.docker_runtime import images

    def _build_image(image_name, client, context_tar):
        import tarfile

        with tempfile.TemporaryDirectory() as d:
            context_tar.seek(0)
            with tarfile.open(fileobj=context_tar) as t:
                t.extractall(d, filter="data")
            df = Path(d) / "Dockerfile"
            lines = df.read_text().splitlines()
            i = next(n for n, l in enumerate(lines) if l.strip().upper().startswith("FROM "))
            inject = [
                "USER root",
                "COPY scb-ca.crt /usr/local/share/ca-certificates/scb-ca.crt",
                "RUN mkdir -p /etc/ssl/certs && cat /usr/local/share/ca-certificates/scb-ca.crt >> /etc/ssl/certs/ca-certificates.crt"
                " && (command -v update-ca-certificates >/dev/null && update-ca-certificates >/dev/null 2>&1 || true)",
                "ENV NODE_EXTRA_CA_CERTS=/usr/local/share/ca-certificates/scb-ca.crt",
            ]
            df.write_text("\n".join(lines[: i + 1] + inject + lines[i + 1 :]) + "\n")
            shutil.copy(CA, Path(d) / "scb-ca.crt")
            proxy = os.environ.get("HTTPS_PROXY", "")
            noproxy = os.environ.get("NO_PROXY", "")
            cmd = ["docker", "build", "--network", "host", "-t", image_name,
                   "--build-arg", f"HTTPS_PROXY={proxy}", "--build-arg", f"https_proxy={proxy}",
                   "--build-arg", f"NO_PROXY={noproxy}", "--build-arg", f"no_proxy={noproxy}", d]
            log = Path(os.environ.get("SCB_BUILD_LOG", "/tmp/scb-build.log"))
            with log.open("a") as f:
                f.write(f"== build {image_name}\n")
                f.flush()
                r = subprocess.run(cmd, stdout=f, stderr=subprocess.STDOUT)
            if r.returncode != 0:
                raise RuntimeError(f"docker build of {image_name} failed; see {log}")
        return client.images.get(image_name)

    images._build_image = _build_image


def main() -> None:
    install_agent()
    import slop_code.agent_runner.agents.scb_adapter  # noqa: F401  (registers the agent)

    patch_build()
    # The agent config union is built at import of the agents package; rebuild it so it knows scb_adapter.
    import slop_code.agent_runner.agents as agents_pkg

    agents_pkg.AgentConfigType = agents_pkg._build_agent_config_type()
    from slop_code.entrypoints.cli import app

    sys.argv = ["slop-code", *sys.argv[1:]]
    app()


if __name__ == "__main__":
    main()
