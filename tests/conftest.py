import socket
import subprocess
import threading
import time
from pathlib import Path

import pytest

from tests.helpers.target_server import TargetServer
from tests.helpers.tcp_client import TCPClient


HOST = "127.0.0.1"
PROXY_PORT = 8888
TARGET_PORT = 9999

PROJECT_ROOT = Path(__file__).resolve().parents[1]


@pytest.fixture(scope="session")
def proxy_binary(tmp_path_factory):
    build_dir = tmp_path_factory.mktemp("build")
    binary = build_dir / "proxy.exe"

    subprocess.run(
        ["go", "build", "-o", str(binary), "main.go"],
        cwd=PROJECT_ROOT,
        check=True,
    )

    return binary


@pytest.fixture(scope="session")
def proxy(proxy_binary):
    process = subprocess.Popen(
        [str(proxy_binary)],
        cwd=PROJECT_ROOT,
    )

    try:
        deadline = time.monotonic() + 5

        while time.monotonic() < deadline:
            if process.poll() is not None:
                pytest.fail("Proxy process terminated")

            try:
                with socket.create_connection(
                    (HOST, PROXY_PORT),
                    timeout=0.2,
                ):
                    break
            except OSError:
                time.sleep(0.1)
        else:
            pytest.fail("Proxy failed to start")

        yield process

    finally:
        process.terminate()

        try:
            process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait()


@pytest.fixture
def target_server():
    servers = []

    def start(greeting=None):
        server = TargetServer(
            HOST,
            TARGET_PORT,
            greeting=greeting,
        )

        thread = threading.Thread(
            target=server.serve_forever,
            daemon=True,
        )

        servers.append((server, thread))
        thread.start()

        return server

    yield start

    for server, thread in reversed(servers):
        server.shutdown()
        server.server_close()
        thread.join(timeout=5)


@pytest.fixture
def client(proxy):
    with TCPClient(HOST, PROXY_PORT) as tcp_client:
        yield tcp_client