from tests.helpers.tcp_client import TCPClient
import pytest


def test_basic_forwarding(proxy, target_server):
    target_server()

    message = b"Hello, ProxyRouter!"

    with TCPClient("127.0.0.1", 8888) as client:
        client.send(message)
        response = client.receive(len(message))

        assert response == message


def test_server_sends_first(proxy, target_server):
    greeting = b"Welcome to Target Server!"

    target_server(greeting=greeting)

    with TCPClient("127.0.0.1", 8888) as client:
        response = client.receive(len(greeting))

        assert response == greeting


def test_multiple_messages(proxy, target_server):
    target_server()

    messages = [
        b"First message",
        b"Second message",
        b"Third message",
    ]

    with TCPClient("127.0.0.1", 8888) as client:
        for message in messages:
            client.send(message)

            response = client.receive(len(message))

            assert response == message


from concurrent.futures import ThreadPoolExecutor
from threading import Barrier


@pytest.mark.parametrize(
    "clients_count",
    [2, 5, 10, 20, 50],
)
def test_concurrent_clients(
    proxy,
    target_server,
    clients_count,
):
    target_server()
    barrier = Barrier(clients_count, timeout=5)

    def send_message(client_id):
        message = f"Client {client_id}".encode()

        with TCPClient("127.0.0.1", 8888) as client:
            barrier.wait()

            client.send(message)
            response = client.receive(len(message))

            assert response == message

    with ThreadPoolExecutor(
        max_workers=clients_count
    ) as executor:
        list(executor.map(
            send_message,
            range(clients_count),
        ))


import os

import pytest


@pytest.mark.parametrize(
    "size",
    [
        1,
        4095,
        4096,
        4097,
        8192,
        65536,
    ],
)
def test_payload_size(proxy, target_server, size):
    target_server()

    message = os.urandom(size)

    with TCPClient("127.0.0.1", 8888) as client:
        client.send(message)
        response = client.receive(size)

        assert response == message

def test_target_unavailable(proxy):
    with TCPClient("127.0.0.1", 8888) as client:
        assert client.connection.recv(1) == b""

    assert proxy.poll() is None


def test_target_recovery(proxy, target_server):
    with TCPClient("127.0.0.1", 8888) as client:
        assert client.connection.recv(1) == b""

    target_server()

    message = b"Recovery check"

    with TCPClient("127.0.0.1", 8888) as client:
        client.send(message)

        assert client.receive(len(message)) == message

    assert proxy.poll() is None


def test_client_isolation(proxy, target_server):
    target_server()

    with TCPClient("127.0.0.1", 8888) as client_1:
        with TCPClient("127.0.0.1", 8888) as client_2:
            client_1.send(b"First")
            client_2.send(b"Second")

            assert client_1.receive(5) == b"First"
            assert client_2.receive(6) == b"Second"

        # Client 2 disconnected

        message = b"Still connected"

        client_1.send(message)

        assert client_1.receive(len(message)) == message