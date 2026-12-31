import "server-only";
import { redirect } from "next/navigation";
import { requestBackend } from "@/lib/backend";
import { getSession } from "@/features/auth/session";
import { withReturnPath } from "@/features/auth/return-path";
import type { OwnedPlatformState, Platform, PublicPlatform, PublicPlatformState } from "./types";

function isPublicPlatform(value: unknown): value is PublicPlatform {
  if (!value || typeof value !== "object") return false;
  return "id" in value && typeof value.id === "number" && "name" in value && typeof value.name === "string" &&
    "slug" in value && typeof value.slug === "string" && "description" in value && (value.description === null || typeof value.description === "string");
}
function isPlatform(value: unknown): value is Platform {
  return isPublicPlatform(value) && "is_public" in value && typeof value.is_public === "boolean" && "status" in value && (value.status === "active" || value.status === "inactive");
}
async function responsePlatform(response: Response): Promise<unknown> {
  try {
    const value: unknown = await response.json();
    if (value && typeof value === "object" && "platform" in value) return value.platform;
  } catch { /* Invalid upstream responses are service errors, not missing platforms. */ }
}

export async function requireCreatorSession(path: string) {
  const session = await getSession();
  if (session.status === "anonymous") redirect(withReturnPath("/login", path));
  if (session.status === "refresh") redirect(withReturnPath("/session", path));
  return session;
}

export async function getOwnedPlatform(path: string): Promise<OwnedPlatformState> {
  const session = await requireCreatorSession(path);
  if (session.status === "unavailable") return { status: "unavailable" };
  if (session.user.status !== "active") return { status: "forbidden" };
  const response = await requestBackend("/me/platform");
  if (!response) return { status: "unavailable" };
  if (response.status === 401) redirect(withReturnPath("/session", path));
  if (response.status === 403) return { status: "forbidden" };
  if (response.status === 404) return { status: "missing" };
  if (!response.ok) return { status: "unavailable" };
  const platform = await responsePlatform(response);
  return isPlatform(platform) ? { status: "ready", platform } : { status: "unavailable" };
}

export async function getPublicPlatform(slug: string): Promise<PublicPlatformState> {
  const response = await requestBackend(`/public/platforms/${encodeURIComponent(slug)}`, { authenticated: false });
  if (response?.status === 404) return { status: "missing" };
  if (!response?.ok) return { status: "unavailable" };
  const platform = await responsePlatform(response);
  return isPublicPlatform(platform) ? { status: "ready", platform } : { status: "unavailable" };
}
