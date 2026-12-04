// Test-only fault injection in front of the real Go API. Never used by production.
// Failures are scoped to one test's token so parallel tests cannot affect others.
import http from "node:http";

const upstream = new URL(process.env.AUTH_TEST_UPSTREAM ?? "http://backend:8080");
const unavailable = new Set();
const rejectMutation = new Set();
const server = http.createServer(async (request, response) => {
  if (request.url === "/__test/health") { response.writeHead(200).end("ok"); return; }
  if (request.url === "/__test/unavailable" || request.url === "/__test/reject-mutation") {
    let body = "";
    for await (const chunk of request) { body += chunk; if (body.length > 4096) { response.writeHead(413).end(); return; } }
    try {
      const { token } = JSON.parse(body);
      if (typeof token !== "string" || !token) throw new Error("missing token");
      const target = request.url === "/__test/unavailable" ? unavailable : rejectMutation;
      if (request.method === "POST") target.add(token);
      else if (request.method === "DELETE") target.delete(token);
      else { response.writeHead(405).end(); return; }
      response.writeHead(204).end();
    } catch { response.writeHead(400).end(); }
    return;
  }
  const values = (request.headers.cookie ?? "").split(";").map((cookie) => {
    const entry = cookie.trim();
    return entry.slice(entry.indexOf("=") + 1);
  });
  if (values.some((value) => unavailable.has(value))) {
    response.writeHead(503, { "Content-Type": "application/json" }).end('{"error":"test service unavailable"}'); return;
  }
  if ((request.method === "POST" && request.url === "/platforms") || (request.method === "PATCH" && request.url === "/me/platform")) {
    const rejected = values.find((value) => rejectMutation.has(value));
    if (rejected) {
      rejectMutation.delete(rejected);
      response.writeHead(401, { "Content-Type": "application/json" }).end('{"error":"unauthenticated"}'); return;
    }
  }
  const proxied = http.request(new URL(request.url, upstream), { method: request.method, headers: { ...request.headers, host: upstream.host } }, (result) => {
    response.writeHead(result.statusCode, result.headers); result.pipe(response);
  });
  proxied.on("error", () => { if (!response.headersSent) response.writeHead(503); response.end(); });
  request.pipe(proxied);
});
server.listen(Number(process.env.PORT ?? 8081), "127.0.0.1");
