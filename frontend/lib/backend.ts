import "server-only";
import { cookies, headers } from "next/headers";

interface BackendOptions {
  method?: "GET" | "POST" | "PATCH" | "DELETE";
  body?: Record<string, string | boolean | number | null>;
  idempotencyKey?: string;
  authenticated?: boolean;
}

export async function requestBackend(path: string, { method = "GET", body, idempotencyKey, authenticated = true }: BackendOptions = {}): Promise<Response | null> {
  const outgoing = new Headers({ Accept: "application/json" });
  if (authenticated) {
    const store = await cookies();
    outgoing.set("Cookie", store.getAll().filter((cookie) => cookie.name === "access_token" || cookie.name === "refresh_token")
      .map((cookie) => `${cookie.name}=${cookie.value}`).join("; "));
    const agent = (await headers()).get("user-agent");
    if (agent) outgoing.set("User-Agent", agent);
  }
  if (body) outgoing.set("Content-Type", "application/json");
  if (idempotencyKey) outgoing.set("Idempotency-Key", idempotencyKey);
  try {
    const base = (process.env.BACKEND_API_URL ?? "http://localhost:8080").replace(/\/$/, "");
    return await fetch(`${base}${path}`, { method, headers: outgoing, body: body ? JSON.stringify(body) : undefined,
      cache: "no-store", redirect: "error", signal: AbortSignal.timeout(8_000) });
  } catch { return null; }
}
