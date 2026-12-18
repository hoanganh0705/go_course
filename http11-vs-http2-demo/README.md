# HTTP/1.1 vs HTTP/2 browser demo

This local demo serves the same page and API over two HTTPS origins:

- HTTP/1.1: https://localhost:8443
- HTTP/2: https://localhost:8444

It launches 12 concurrent fetch requests. Resource 1 deliberately takes 2.5 seconds; the other resources take 400 ms. The browser Network panel lets you inspect the negotiated protocol and connection reuse.

## Requirements

- Node.js 18+ (20+ recommended)
- OpenSSL
- A modern Chromium-based browser

## 1. Generate a local certificate

From this project directory:

```bash
mkdir -p cert

openssl req -x509 -newkey rsa:2048 -nodes \
  -keyout cert/localhost-key.pem \
  -out cert/localhost-cert.pem \
  -days 365 \
  -subj "/CN=localhost" \
  -addext "subjectAltName=DNS:localhost,IP:127.0.0.1"
```

This is a self-signed development certificate, not for production.

## 2. Start the servers

```bash
node server.js
```

You should see:

```text
HTTP/1.1 demo: https://localhost:8443
HTTP/2 demo:  https://localhost:8444
```

## 3. Trust the local certificate in your browser

Open `https://localhost:8443` and `https://localhost:8444`. Your browser will show a certificate warning because the certificate is self-signed. For this local learning demo only, use the browser's advanced option to proceed.

If the browser refuses to proceed, import `cert/localhost-cert.pem` into your local development trust store, then restart the browser. Do not use this certificate for real services.

## 4. Run the comparison

1. Open `https://localhost:8443`.
2. Open DevTools → Network.
3. Right-click the Network table header and enable **Protocol** and **Connection ID** if available.
4. Click **Run 12 concurrent requests**.
5. Repeat at `https://localhost:8444`.

Expected:
- HTTP/1.1 shows `http/1.1` and commonly several connection IDs.
- HTTP/2 shows `h2` and commonly one connection ID, with distinct HTTP/2 stream IDs in the server terminal.
- HTTP/2 can complete the quick resources while the deliberately slow resource 1 is still pending.

The exact number of HTTP/1.1 connections and timing depends on browser behavior, machine load, and network stack.

## What this demo does and does not prove

It demonstrates:
- HTTP/1.1 persistent connections and browser connection pooling.
- HTTP/2 multiplexing multiple streams over one TCP connection.
- How independent quick responses can finish before a slow response on HTTP/2.

It does **not** demonstrate HTTP/1.1 pipelining HOL blocking. Modern browsers generally do not use HTTP/1.1 pipelining; they use multiple TCP connections instead. HTTP/2 also still has TCP-level head-of-line blocking when packet loss occurs.

## Stop

Press `Ctrl+C` in the terminal.
