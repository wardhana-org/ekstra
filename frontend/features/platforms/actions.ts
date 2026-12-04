"use server";

import { redirect } from "next/navigation";
import { requestBackend } from "@/lib/backend";
import { getResponseError } from "@/features/auth/api";
import { withReturnPath } from "@/features/auth/return-path";
import { requireCreatorSession } from "./api";

function field(data: FormData, name: string): string {
  const value = data.get(name);
  return typeof value === "string" ? value : "";
}

async function mutatePlatform(path: string, method: "POST" | "PATCH", body: Record<string, string | boolean>, success: string): Promise<never> {
  const session = await requireCreatorSession(path);
  if (session.status === "unavailable") redirect(`${path}?error=service`);
  if (session.user.status !== "active") redirect(`${path}?error=forbidden`);
  if (new TextEncoder().encode(JSON.stringify(body)).length > 64 * 1024) redirect(`${path}?error=invalid`);
  const response = await requestBackend(method === "POST" ? "/platforms" : "/me/platform", { method, body });
  if (!response) redirect(`${path}?error=service`);
  // Returning to a safe GET deliberately discards the mutation, never replaying it.
  if (response.status === 401) redirect(withReturnPath("/session", path));
  if (response.status === 403) redirect(`${path}?error=forbidden`);
  if (response.status === 404) redirect("/creator");
  if (response.status === 409) {
    const error = await getResponseError(response);
    if (error === "user already owns a platform") redirect("/creator?notice=exists");
    redirect(`${path}?error=${error === "platform slug already in use" ? "slug" : "service"}`);
  }
  if (!response.ok) redirect(`${path}?error=${response.status === 400 || response.status === 413 ? "invalid" : "service"}`);
  redirect(success);
}

export async function createPlatform(data: FormData): Promise<never> {
  return mutatePlatform("/creator/new", "POST", { name: field(data, "name"), slug: field(data, "slug"), description: field(data, "description") }, "/creator?notice=created");
}
export async function savePlatform(data: FormData): Promise<never> {
  return mutatePlatform("/creator/settings", "PATCH", { name: field(data, "name"), description: field(data, "description") }, "/creator/settings?notice=saved");
}
export async function makePlatformPublic(): Promise<never> {
  return mutatePlatform("/creator/settings", "PATCH", { is_public: true }, "/creator/settings?notice=public");
}
export async function makePlatformPrivate(): Promise<never> {
  return mutatePlatform("/creator/settings", "PATCH", { is_public: false }, "/creator/settings?notice=private");
}
