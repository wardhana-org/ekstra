// Run from any directory: node scripts/test-auth.mjs
import { spawn } from "node:child_process";
import { randomUUID } from "node:crypto";
import { access, cp, mkdtemp, readdir, readFile, rm, writeFile } from "node:fs/promises";
import net from "node:net";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const frontend = path.join(root, "frontend");
const backend = path.join(root, "backend");
const container = `ekstra-auth-test-${randomUUID()}`;
const containers = new Set([container]);
const children = new Set();
const servers = [];
const abort = new AbortController();
for (const signal of ["SIGINT", "SIGTERM"]) process.on(signal, () => abort.abort());

function launch(command, args, { cwd = root, env = {}, input, capture = false, server = false } = {}) {
  const child = spawn(command, args, {
    cwd, env: { ...process.env, ...env }, windowsHide: true,
    stdio: [input === undefined ? "ignore" : "pipe", "pipe", "pipe"],
    signal: abort.signal,
  });
  children.add(child);
  let output = "";
  for (const stream of [child.stdout, child.stderr]) stream.on("data", (data) => {
    output = (output + data).slice(-24_000);
    if (!capture && !server) process.stdout.write(data);
  });
  if (input !== undefined) { child.stdin.on("error", () => {}); child.stdin.end(input); }
  const done = new Promise((resolve, reject) => {
    child.on("error", reject);
    child.on("close", (code) => {
      children.delete(child);
      if (code === 0) resolve(output.trim());
      else reject(new Error(`${path.basename(command)} exited ${code}\n${capture || server ? output : ""}`));
    });
  });
  // Long-running servers are checked by waitFor and stopped in finally.
  if (server) { done.catch(() => {}); servers.push({ child, output: () => output }); }
  return { child, done };
}
const run = (command, args, options) => launch(command, args, options).done;
const node = (file, args = [], options) => run(process.execPath, [file, ...args], options);

async function freePort() {
  const socket = net.createServer();
  await new Promise((resolve, reject) => { socket.once("error", reject); socket.listen(0, "127.0.0.1", resolve); });
  const port = socket.address().port;
  await new Promise((resolve) => socket.close(resolve));
  return port;
}

async function waitFor(check, description) {
  for (let attempt = 0; attempt < 100; attempt++) {
    abort.signal.throwIfAborted();
    try { if (await check()) return; } catch { /* Retry while a service starts. */ }
    await new Promise((resolve) => setTimeout(resolve, 300));
  }
  throw new Error(`Timed out waiting for ${description}`);
}
const ready = (url) => async () => (await fetch(url, { signal: AbortSignal.timeout(1000) })).ok;

async function checkNginx(temporary) {
  console.log("Checking request forwarding through the local Nginx configuration...");
  const echoConfig = path.join(temporary, "nginx-echo.conf");
  await writeFile(echoConfig, `server {
    listen 8080;
    listen 3000;
    location / {
      return 200 "$http_host|$http_x_forwarded_host|$http_origin|$http_sec_fetch_site|$uri|$server_port";
    }
  }\n`);
  const nginx = `${container}-nginx`;
  containers.add(nginx);
  await run("docker", ["run", "--detach", "--name", nginx, "-p", "127.0.0.1::80",
    "--add-host", "backend:127.0.0.1", "--add-host", "frontend:127.0.0.1",
    "--mount", `type=bind,src=${path.join(root, "docker/nginx/local.conf")},dst=/etc/nginx/conf.d/default.conf,readonly`,
    "--mount", `type=bind,src=${echoConfig},dst=/etc/nginx/conf.d/echo.conf,readonly`,
    "nginx:1.27-alpine"], { capture: true });
  const binding = await run("docker", ["port", nginx, "80/tcp"], { capture: true });
  const origin = `http://${binding}`;
  await waitFor(ready(`${origin}/ready`), "Nginx");
  for (const [route, upstreamPort] of [["/api/probe", 8080], ["/probe", 3000]]) {
    const response = await fetch(`${origin}${route}`, { method: "POST", headers: {
      Origin: origin, "Sec-Fetch-Site": "same-origin", "X-Forwarded-Host": "untrusted.example",
    }, signal: AbortSignal.timeout(1000) });
    const expected = `${binding}|${binding}|${origin}|same-origin|/probe|${upstreamPort}`;
    const forwarded = await response.text();
    if (!response.ok || forwarded !== expected) {
      throw new Error(`Unexpected Nginx forwarding for ${route}: ${response.status} ${forwarded}`);
    }
  }
}

let temporary;
try {
  await access(path.join(frontend, "node_modules/@playwright/test/package.json"));
  await run("docker", ["version", "--format", "{{.Server.Version}}"]);
  await run("go", ["version"]);
  temporary = await mkdtemp(path.join(os.tmpdir(), "ekstra-auth-test-"));
  console.log("Starting an isolated, temporary PostgreSQL database...");
  await run("docker", ["run", "--detach", "--name", container, "--tmpfs", "/var/lib/postgresql", "-p", "127.0.0.1::5432", "-e", "POSTGRES_PASSWORD=auth_test_only", "-e", "POSTGRES_DB=ekstra_auth_test_e2e", "postgres:18-alpine"], { capture: true });
  // The entrypoint briefly runs a socket-only server while initializing databases.
  // Verify the intended database over TCP so that temporary server cannot pass.
  await waitFor(async () => { await run("docker", ["exec", container, "psql", "-h", "127.0.0.1", "-U", "postgres", "-d", "ekstra_auth_test_e2e", "-tAc", "SELECT 1"], { capture: true }); return true; }, "PostgreSQL");
  const binding = await run("docker", ["port", container, "5432/tcp"], { capture: true });
  const dbPort = binding.split(":").at(-1);
  await run("docker", ["exec", container, "psql", "-U", "postgres", "-d", "ekstra_auth_test_e2e", "-v", "ON_ERROR_STOP=1", "-c", "CREATE DATABASE ekstra_auth_test_integration"], { capture: true });
  const goEnv = { GIN_MODE: "test", TEST_DATABASE_URL: `postgres://postgres:auth_test_only@127.0.0.1:${dbPort}/ekstra_auth_test_integration?sslmode=disable` };
  console.log("Running Go unit and real-database API tests...");
  await run("go", ["test", ...(process.platform === "linux" ? ["-race"] : []), "-tags=integration", "-count=1", "-timeout=3m", "./..."], { cwd: backend, env: goEnv });
  await run("go", ["vet", "-tags=integration", "./..."], { cwd: backend, env: goEnv });
  await checkNginx(temporary);
  const migrations = path.join(backend, "migrations");
  for (const file of (await readdir(migrations)).filter((file) => file.endsWith(".up.sql")).sort()) {
    await run("docker", ["exec", "-i", container, "psql", "-U", "postgres", "-d", "ekstra_auth_test_e2e", "-v", "ON_ERROR_STOP=1"], { input: await readFile(path.join(migrations, file)), capture: true });
  }
  const apiPort = await freePort();
  const proxyPort = await freePort();
  const webPort = await freePort();
  const apiURL = `http://127.0.0.1:${apiPort}`;
  const proxyURL = `http://127.0.0.1:${proxyPort}`;
  const baseURL = `http://127.0.0.1:${webPort}`;
  console.log("Linting and building the production frontend...");
  await node("node_modules/eslint/bin/eslint.js", ["."], { cwd: frontend });
  await node("node_modules/next/dist/bin/next", ["build"], { cwd: frontend, env: { BACKEND_API_URL: proxyURL, NEXT_TELEMETRY_DISABLED: "1" } });
  const standalone = path.join(frontend, ".next/standalone");
  await cp(path.join(frontend, ".next/static"), path.join(standalone, ".next/static"), { recursive: true });
  await cp(path.join(frontend, "public"), path.join(standalone, "public"), { recursive: true });
  const binary = path.join(temporary, process.platform === "win32" ? "auth-test-api.exe" : "auth-test-api");
  await run("go", ["build", "-o", binary, "./cmd/api"], { cwd: backend });
  launch(binary, [], { cwd: temporary, server: true, env: {
    APP_ENV: "test", APP_PORT: String(apiPort), GIN_MODE: "test", DB_HOST: "127.0.0.1", DB_PORT: dbPort,
    PLATFORM_DRAFT_LIMIT: "20",
    DB_USER: "postgres", DB_PASSWORD: "auth_test_only", DB_NAME: "ekstra_auth_test_e2e", DB_SSLMODE: "disable",
    AUTH_COOKIE_SECURE: "false", AUTH_COOKIE_DOMAIN: "", AUTH_COOKIE_SAME_SITE: "lax", TRUSTED_PROXIES: "",
  } });
  await waitFor(ready(`${apiURL}/ready`), "Go API");
  launch(process.execPath, ["tests/support/backend-proxy.mjs"], { cwd: frontend, server: true, env: { AUTH_TEST_UPSTREAM: apiURL, PORT: String(proxyPort) } });
  await waitFor(ready(`${proxyURL}/__test/health`), "test fault proxy");
  launch(process.execPath, ["server.js"], { cwd: standalone, server: true, env: { BACKEND_API_URL: proxyURL, HOSTNAME: "127.0.0.1", PORT: String(webPort), NEXT_TELEMETRY_DISABLED: "1" } });
  await waitFor(ready(baseURL), "Next.js");
  console.log("Running browser authentication tests with and without JavaScript...");
  await node("node_modules/@playwright/test/cli.js", ["test"], { cwd: frontend, env: {
    AUTH_TEST_BASE_URL: baseURL, AUTH_TEST_API_URL: proxyURL, AUTH_TEST_DIRECT_API_URL: apiURL,
  } });
  console.log("Authentication suite passed.");
} catch (error) {
  for (const server of servers) console.error(server.output());
  console.error(error.message);
  process.exitCode = 1;
} finally {
  // Cleanup also runs after a test failure or Ctrl+C. Only owned child processes,
  // the uniquely named containers, and the verified temporary directory are removed.
  for (const child of children) {
    if (process.platform === "win32") {
      await new Promise((resolve) => {
        const killer = spawn("taskkill", ["/PID", String(child.pid), "/T", "/F"], { windowsHide: true, stdio: "ignore" });
        killer.on("error", resolve); killer.on("close", resolve);
      });
    } else child.kill("SIGTERM");
  }
  for (const name of containers) {
    await new Promise((resolve) => {
      const cleanup = spawn("docker", ["rm", "--force", "--volumes", name], { windowsHide: true, stdio: "ignore" });
      cleanup.on("error", resolve); cleanup.on("close", (code) => {
        if (code !== 0) console.error(`Check cleanup with: docker rm --force --volumes ${name}`);
        resolve();
      });
    });
  }
  if (temporary && path.dirname(temporary) === path.resolve(os.tmpdir()) && path.basename(temporary).startsWith("ekstra-auth-test-")) await rm(temporary, { recursive: true, force: true });
}
