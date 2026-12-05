import socket


class TCPClient:

    def __init__(self, host, port, timeout=5):
        self.connection = socket.create_connection(
            (host, port),
            timeout=timeout,
        )

    def send(self, data: bytes):
        self.connection.sendall(data)

    def receive(self, size: int) -> bytes:
        result = bytearray()

        while len(result) < size:
            chunk = self.connection.recv(
                min(4096, size - len(result))
            )

            if not chunk:
                raise EOFError(
                    f"Expected {size} bytes, "
                    f"received {len(result)}"
                )

            result.extend(chunk)

        return bytes(result)

    def close(self):
        self.connection.close()

    def __enter__(self):
        return self

    def __exit__(self, exc_type, exc_val, exc_tb):
        self.close()