"""Opt-in OpenCode V2 host test of the Stop gate and the rule notice.

A real `opencode serve` loads the generated plugin from <root>/.opencode/plugins
and talks to a loopback chat-completions stub; `auto` on PATH is a fake that
logs each call and blocks the first stop. Passes when the notice reaches the
system prompt, the first finished execution is sent back with the gate's
reason as the next user turn, and the answer to it is judged with
stop_hook_active set and allowed.

usage: native_v2_gate_probe.py <root> <opencode> <auto-log>
"""
import base64, json, os, re, signal, socket, subprocess, sys, threading, time, urllib.parse, urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

root, binary, auto_log = Path(sys.argv[1]), sys.argv[2], Path(sys.argv[3])
bodies = []


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def reply(self, data, ctype):
        self.send_response(200)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        self.reply(json.dumps({"object": "list", "data": [{"id": "m", "object": "model"}]}).encode(), "application/json")

    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers.get("Content-Length", "0"))))
        bodies.append(body)
        if len(bodies) > 6:
            self.send_error(429)
            return
        delta = {"role": "assistant", "content": "REPLY_%d" % len(bodies)}
        usage = {"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2}
        if not body.get("stream"):
            self.reply(json.dumps({"id": "x", "object": "chat.completion", "model": "m", "choices": [{"index": 0, "message": delta, "finish_reason": "stop"}], "usage": usage}).encode(), "application/json")
            return
        chunks = [{"id": "x", "object": "chat.completion.chunk", "model": "m", "choices": [{"index": 0, "delta": delta, "finish_reason": None}]},
                  {"id": "x", "object": "chat.completion.chunk", "model": "m", "choices": [{"index": 0, "delta": {}, "finish_reason": "stop"}], "usage": usage}]
        self.reply(("".join("data: " + json.dumps(c) + "\n\n" for c in chunks) + "data: [DONE]\n\n").encode(), "text/event-stream")


def main():
    stub = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    threading.Thread(target=stub.serve_forever, daemon=True).start()
    env = {k: os.environ[k] for k in ("PATH", "LANG", "TMPDIR", "USER", "AUTO_FAKE_LOG") if k in os.environ}
    env["HOME"] = str(root / "isolated" / "home")
    for key, suffix in (("XDG_CONFIG_HOME", "config"), ("XDG_DATA_HOME", "data"), ("XDG_CACHE_HOME", "cache"), ("XDG_STATE_HOME", "state")):
        path = root / "isolated" / suffix
        path.mkdir(parents=True, exist_ok=True)
        env[key] = str(path)
    (Path(env["XDG_CONFIG_HOME"]) / "opencode").mkdir(exist_ok=True)
    (Path(env["XDG_CONFIG_HOME"]) / "opencode" / "opencode.json").write_text("{}")
    config = {"model": "fixture/m", "providers": {"fixture": {"package": "@opencode/ai/providers/openai-compatible", "settings": {"baseURL": "http://127.0.0.1:%d/v1" % stub.server_address[1], "apiKey": "synthetic-fixture-only"}, "models": {"m": {"modelID": "m"}}}}}
    (root / "opencode.json").write_text(json.dumps(config))
    with socket.socket() as lease:
        lease.bind(("127.0.0.1", 0))
        port = lease.getsockname()[1]
    base = "http://127.0.0.1:%d" % port
    server_log = open(root / "server.log", "w")
    server = subprocess.Popen([binary, "serve", "--hostname", "127.0.0.1", "--port", str(port)], cwd=root, env=env, stdout=server_log, stderr=subprocess.STDOUT, start_new_session=True)
    auth = [None]

    def request(method, path, body=None, timeout=15):
        data = None if body is None else json.dumps(body).encode()
        req = urllib.request.Request(base + path, data=data, method=method, headers={"Content-Type": "application/json", "Authorization": auth[0] or ""})
        with urllib.request.build_opener(urllib.request.ProxyHandler({})).open(req, timeout=timeout) as resp:
            raw = resp.read()
            return json.loads(raw) if raw else None

    try:
        deadline = time.monotonic() + 25
        while True:
            if time.monotonic() > deadline or server.poll() is not None:
                raise RuntimeError("OpenCode server did not start")
            text = (root / "server.log").read_text()
            match = re.search(r"^server password (\S+)$", text, re.M)
            if match and base in text:
                auth[0] = "Basic " + base64.b64encode(("opencode:" + match.group(1)).encode()).decode()
                try:
                    if request("GET", "/api/info", timeout=1):
                        break
                except Exception:
                    pass
            time.sleep(.1)
        location = "?" + urllib.parse.urlencode({"location": json.dumps({"directory": str(root)})})
        session = request("POST", "/api/session" + location, {"title": "autopus-gate-fixture", "location": {"directory": str(root)}, "model": {"providerID": "fixture", "id": "m"}})["data"]["id"]
        request("POST", "/api/session/%s/prompt" % session, {"text": "GATE_FIXTURE_PROMPT"})
        # The gate's follow-up starts a second execution after the first ends;
        # wait for both stops to be judged.
        deadline = time.monotonic() + 40
        while time.monotonic() < deadline:
            calls = [json.loads(l) for l in auto_log.read_text().splitlines()] if auto_log.exists() else []
            if len([c for c in calls if c["args"][:2] == ["verify", "stop"]]) >= 2:
                break
            time.sleep(.2)
        time.sleep(1)
        calls = [json.loads(l) for l in auto_log.read_text().splitlines()] if auto_log.exists() else []
        stops = [c for c in calls if c["args"][:2] == ["verify", "stop"]]
        notices = [c for c in calls if c["args"][:2] == ["rules", "notice"]]
        users = [[m.get("content") for m in b.get("messages", []) if m.get("role") == "user"] for b in bodies]
        systems = [json.dumps([m for m in b.get("messages", []) if m.get("role") == "system"]) for b in bodies]
        report = {"stub_requests": len(bodies), "users": users, "stops": stops, "notices": notices}
        print(json.dumps(report, indent=1)[:4000])
        problems = []
        if len(stops) != 2:
            problems.append("want 2 stop judgments, got %d" % len(stops))
        else:
            first, second = (json.loads(s["stdin"]) for s in stops)
            if first.get("session_id") != session or first.get("cwd") != str(root) or first.get("stop_hook_active") is not False or first.get("last_assistant_message") != "REPLY_1":
                problems.append("first stop payload: %r" % first)
            if second.get("stop_hook_active") is not True or second.get("last_assistant_message") != "REPLY_2":
                problems.append("second stop payload: %r" % second)
        if len(bodies) != 2 or "AUTOPUS_GATE_REASON" not in json.dumps(users[1] if len(users) > 1 else []):
            problems.append("gate reason was not the next user turn")
        if not notices or not systems or "AUTOPUS_NOTICE_MARKER" not in systems[0]:
            problems.append("rule notice did not reach the first system prompt")
        if problems:
            raise RuntimeError("; ".join(problems))
        print("NATIVE_V2_GATE_PASS")
    finally:
        if server.poll() is None:
            os.killpg(server.pid, signal.SIGTERM)
            try:
                server.wait(timeout=5)
            except subprocess.TimeoutExpired:
                os.killpg(server.pid, signal.SIGKILL)
                server.wait(timeout=5)
        stub.shutdown()
        server_log.close()


if __name__ == "__main__":
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(143))
    main()
