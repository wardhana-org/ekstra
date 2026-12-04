import "server-only";
import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import { requestBackend } from "@/lib/backend";

const authCookieNames = new Set(["access_token", "refresh_token"]);
type AuthEndpoint = "login" | "register" | "me" | "refresh" | "logout";

export async function requestAuth(endpoint: AuthEndpoint, body?: Record<string, string>): Promise<Response | null> {
  return requestBackend(`/auth/${endpoint}`, { method: endpoint === "me" ? "GET" : "POST", body });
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
