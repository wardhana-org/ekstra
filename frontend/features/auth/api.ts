import "server-only";
import { cookies, headers } from "next/headers";
import { NextResponse } from "next/server";

const authCookieNames = new Set(["access_token", "refresh_token"]);
type AuthEndpoint = "login" | "register" | "me" | "refresh" | "logout";

export async function requestAuth(endpoint: AuthEndpoint, body?: Record<string, string>): Promise<Response | null> {
  const cookieStore = await cookies();
  const incomingHeaders = await headers();
  const outgoingHeaders = new Headers({ Accept: "application/json" });
  outgoingHeaders.set("Cookie", cookieStore.getAll()
    .filter((cookie) => authCookieNames.has(cookie.name))
    .map((cookie) => `${cookie.name}=${cookie.value}`).join("; "));
  const userAgent = incomingHeaders.get("user-agent");
  if (userAgent) outgoingHeaders.set("User-Agent", userAgent);
  if (body) outgoingHeaders.set("Content-Type", "application/json");
  try {
    const base = (process.env.BACKEND_API_URL ?? "http://localhost:8080").replace(/\/$/, "");
    return await fetch(`${base}/auth/${endpoint}`, {
      method: endpoint === "me" ? "GET" : "POST",
      headers: outgoingHeaders,
      body: body ? JSON.stringify(body) : undefined,
      cache: "no-store",
      redirect: "error",
      signal: AbortSignal.timeout(8_000),
    });
  } catch {
    return null;
  }
}

// Next's public response-cookie API preserves expiry, domain, Secure and SameSite.
// Called only from Server Actions, where response cookies can be written.
export async function applyAuthCookies(response: Response): Promise<void> {
  const parsed = new NextResponse(null, { headers: response.headers });
  const store = await cookies();
  for (const cookie of parsed.cookies.getAll()) {
    if (authCookieNames.has(cookie.name)) store.set({ ...cookie, httpOnly: true });
  }
}

export async function getResponseError(response: Response): Promise<string> {
  try {
    const value: unknown = await response.json();
    if (value && typeof value === "object" && "error" in value && typeof value.error === "string") return value.error;
  } catch { /* Non-JSON proxy failures use the generic message. */ }
  return "";
}
