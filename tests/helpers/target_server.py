import socketserver


class TargetHandler(socketserver.BaseRequestHandler):

    def handle(self):
        if self.server.greeting:
            self.request.sendall(self.server.greeting)

        while True:
            data = self.request.recv(4096)

            if not data:
                break

            self.request.sendall(data)


class TargetServer(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True
    request_queue_size = 128

    def __init__(self, host, port, greeting=None):
        self.greeting = greeting

        super().__init__(
            (host, port),
            TargetHandler,
        )