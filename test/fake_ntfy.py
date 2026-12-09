"""Fake ntfy server for wfar's tests.

Binds a free port on 127.0.0.1 and writes it to the file named by argv[1].
Prints each POST as one line, path|title|priority|authorization|body, using "-"
for a missing header. Answers 500 on /fail and 200 everywhere else.
"""
import http.server
import os
import sys


class Handler(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length", 0))).decode()
        fields = [
            self.path,
            self.headers.get("Title", "-"),
            self.headers.get("Priority", "-"),
            self.headers.get("Authorization", "-"),
            body,
        ]
        print("|".join(fields), flush=True)
        self.send_response(500 if self.path == "/fail" else 200)
        self.end_headers()

    def log_message(self, *args):
        pass


server = http.server.HTTPServer(("127.0.0.1", 0), Handler)
port_file = sys.argv[1]
with open(port_file + ".tmp", "w") as f:
    f.write(str(server.server_address[1]))
os.replace(port_file + ".tmp", port_file)
server.serve_forever()
