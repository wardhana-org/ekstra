import "server-only";
import { cache } from "react";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { requestAuth } from "./api";
import type { Session, User } from "./types";
import { getReturnPath, withReturnPath } from "./return-path";

function isUser(value: unknown): value is User {
  if (!value || typeof value !== "object") return false;
  return "id" in value && typeof value.id === "number" &&
    "email" in value && typeof value.email === "string" &&
    "username" in value && typeof value.username === "string" &&
    "status" in value && typeof value.status === "string";
}

// Deduplicate layout/page checks within one render, never across users.
export const getSession = cache(async (): Promise<Session> => {
  const store = await cookies();
  const fallback: Session = { status: store.get("refresh_token")?.value ? "refresh" : "anonymous" };
  if (!store.get("access_token")?.value) return fallback;
  const response = await requestAuth("me");
  if (!response) return { status: "unavailable" };
  if (response.status === 401) return fallback;
  if (!response.ok) return { status: "unavailable" };
  try {
    const body: unknown = await response.json();
    if (body && typeof body === "object" && "user" in body && isUser(body.user)) return { status: "authenticated", user: body.user };
  } catch { /* Invalid upstream data is not a logout. */ }
  return { status: "unavailable" };
});

export async function checkAuthPage(next: unknown = "/account"): Promise<Session> {
  const session = await getSession();
  if (session.status === "authenticated") redirect(getReturnPath(next));
  if (session.status === "refresh") redirect(withReturnPath("/session", next));
  return session;
}
