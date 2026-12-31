// Test-only fault injection in front of the real Go API. Never used by production.
// Failures are scoped to one test's token so parallel tests cannot affect others.
import http from "node:http";

const upstream = new URL(process.env.AUTH_TEST_UPSTREAM ?? "http://backend:8080");
const unavailable = new Set();
const rejectMutation = new Set();
const loseCreateResponse = new Set();
const inactivePlatform = new Set();
const server = http.createServer(async (request, response) => {
  if (request.url === "/__test/health") { response.writeHead(200).end("ok"); return; }
  if (["/__test/unavailable", "/__test/reject-mutation", "/__test/lose-draft-response", "/__test/inactive-platform"].includes(request.url)) {
    let body = "";
    for await (const chunk of request) { body += chunk; if (body.length > 4096) { response.writeHead(413).end(); return; } }
    try {
      const { token } = JSON.parse(body);
      if (typeof token !== "string" || !token) throw new Error("missing token");
      const target = request.url === "/__test/unavailable" ? unavailable : request.url === "/__test/reject-mutation" ? rejectMutation : request.url === "/__test/lose-draft-response" ? loseCreateResponse : inactivePlatform;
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
  if ((request.method === "POST" && (request.url === "/platforms" || /^\/platforms\/[1-9][0-9]*\/content$/.test(request.url))) || (request.method === "PATCH" && (request.url === "/me/platform" || /^\/content\/[1-9][0-9]*$/.test(request.url)))) {
    const rejected = values.find((value) => rejectMutation.has(value));
    if (rejected) {
      rejectMutation.delete(rejected);
      response.writeHead(401, { "Content-Type": "application/json" }).end('{"error":"unauthenticated"}'); return;
    }
  }
  const proxied = http.request(new URL(request.url, upstream), { method: request.method, headers: { ...request.headers, host: upstream.host } }, (result) => {
    const lostToken = values.find((value) => loseCreateResponse.has(value));
    if (lostToken && request.method === "POST" && /^\/platforms\/[1-9][0-9]*\/content$/.test(request.url) && (result.statusCode === 200 || result.statusCode === 201)) {
      loseCreateResponse.delete(lostToken);
      // Consume the confirmed upstream result, then hide it from Next.js. The
      // real database has committed; retry must resolve the same compose key.
      result.resume();
      result.on("end", () => response.writeHead(503, { "Content-Type": "application/json" }).end('{"error":"test lost creation response"}'));
      return;
    }
    if (request.method === "GET" && request.url === "/me/platform" && result.statusCode === 200 && values.some((value) => inactivePlatform.has(value))) {
      // UI-only status simulation; database tests establish actual write guards.
      let body = "";
      result.on("data", (chunk) => { body += chunk; });
      result.on("end", () => {
        const parsed = JSON.parse(body); parsed.platform.status = "inactive";
        const updated = JSON.stringify(parsed);
        response.writeHead(200, { "Content-Type": "application/json", "Cache-Control": "no-store" }).end(updated);
      });
      return;
    }
    response.writeHead(result.statusCode, result.headers); result.pipe(response);
  });
  proxied.on("error", () => { if (!response.headersSent) response.writeHead(503); response.end(); });
  request.pipe(proxied);
});
server.listen(Number(process.env.PORT ?? 8081), "127.0.0.1");
