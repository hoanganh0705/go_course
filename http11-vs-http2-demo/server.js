const fs = require("node:fs");
const path = require("node:path");
const https = require("node:https");
const http2 = require("node:http2");

const KEY = path.join(__dirname, "cert", "localhost-key.pem");
const CERT = path.join(__dirname, "cert", "localhost-cert.pem");
const PUBLIC = path.join(__dirname, "public");

if (!fs.existsSync(KEY) || !fs.existsSync(CERT)) {
  console.error(
    "TLS certificate not found. Follow the setup steps in README.md.",
  );
  process.exit(1);
}

const MAX_DELAY_MS = 5000;

let nextConnectionId = 1;
const connectionIds = new WeakMap();

// One id per TCP connection.
// h1: the socket itself. h2: the Http2Session (one session = one connection;
// req.stream.session is a stable object, unlike the compat-layer socket proxy).
function getConnectionId(req, protocol) {
  const key = protocol === "h2" ? req.stream.session : req.socket;
  if (!connectionIds.has(key)) connectionIds.set(key, nextConnectionId++);
  return connectionIds.get(key);
}

function handleRequest(req, res, protocol) {
  const url = new URL(req.url, "https://localhost");

  // GET /api/resource?name=report-1&delay=2200
  // The client decides how long each resource "takes" on the server,
  // so one page can describe a whole scenario.
  if (url.pathname === "/api/resource") {
    const name = url.searchParams.get("name") || "unnamed";
    const requested = Number(url.searchParams.get("delay"));
    const delayMs = Number.isFinite(requested)
      ? Math.min(Math.max(requested, 0), MAX_DELAY_MS)
      : 0;

    const connectionId = getConnectionId(req, protocol);
    const streamId = protocol === "h2" ? req.stream.id : null;

    console.log(
      `[${protocol.toUpperCase()}] connection=${connectionId}` +
        (streamId !== null ? ` stream=${streamId}` : "") +
        ` ${name} delay=${delayMs}ms`,
    );

    setTimeout(() => {
      res.writeHead(200, {
        "content-type": "application/json; charset=utf-8",
        "cache-control": "no-store",
        // The page is served from one port but calls both ports, so it needs
        // CORS, plus Timing-Allow-Origin so the browser exposes queue timings.
        "access-control-allow-origin": "*",
        "timing-allow-origin": "*",
      });
      res.end(
        JSON.stringify({ name, delayMs, protocol, connectionId, streamId }),
      );
    }, delayMs);
    return;
  }

  if (url.pathname === "/" || url.pathname === "/index.html") {
    const html = fs.readFileSync(path.join(PUBLIC, "index.html"));
    res.writeHead(200, {
      "content-type": "text/html; charset=utf-8",
      "cache-control": "no-store",
    });
    res.end(html);
    return;
  }

  res.writeHead(404, { "content-type": "text/plain" });
  res.end("Not found");
}

const tls = { key: fs.readFileSync(KEY), cert: fs.readFileSync(CERT) };

const h1Server = https.createServer(tls, (req, res) =>
  handleRequest(req, res, "h1"),
);
// Node closes idle h1 connections after 5s by default. Keep them longer so a
// second run reuses the same connections, like a real browser session would.
h1Server.keepAliveTimeout = 30_000;

const h2Server = http2.createSecureServer(tls, (req, res) =>
  handleRequest(req, res, "h2"),
);

h1Server.listen(8443, "127.0.0.1", () => {
  console.log("HTTP/1.1 demo: https://localhost:8443");
});
h2Server.listen(8444, "127.0.0.1", () => {
  console.log("HTTP/2 demo:  https://localhost:8444");
});
