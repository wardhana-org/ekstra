"use server";

import { redirect } from "next/navigation";
import { requestBackend } from "@/lib/backend";
import { withReturnPath } from "@/features/auth/return-path";
import { getOwnedPlatform } from "@/features/platforms/api";
import { responseContent } from "./api";
import { getResponseError } from "@/features/auth/api";
import { isComposeKey, isPositiveID } from "./types";

function field(data: FormData, name: string): string {
  const value = data.get(name);
  return typeof value === "string" ? value : "";
}

function failure(response: Response | null, path: string): never {
  if (response?.status === 401) redirect(withReturnPath("/session", path));
  const error = response?.status === 403 ? "forbidden" : response?.status === 404 ? "missing" :
    response?.status === 409 ? "conflict" : response?.status === 400 || response?.status === 413 || response?.status === 422 ? "invalid" : "service";
  redirect(`${path}${path.includes("?") ? "&" : "?"}error=${error}`);
}

export async function createVideoDraft(data: FormData): Promise<never> {
  const key = field(data, "compose");
  if (!isComposeKey(key)) redirect("/creator/content/new?error=invalid");
  const path = `/creator/content/new?compose=${key}`;
  const state = await getOwnedPlatform(path);
  if (state.status === "missing") redirect("/creator/new");
  if (state.status !== "ready") redirect(`${path}&error=${state.status === "forbidden" ? "forbidden" : "service"}`);
  if (state.platform.status !== "active") redirect(`${path}&error=forbidden`);
  const response = await requestBackend(`/platforms/${state.platform.id}/content`, {
    method: "POST", body: { contentType: "VIDEO" }, idempotencyKey: key,
  });
  if (response?.status === 409 && await getResponseError(response.clone()) === "platform draft limit reached") redirect(`${path}&error=limit`);
  if (!response?.ok) failure(response, path);
  const content = await responseContent(response);
  if (!content || content.platformId !== state.platform.id) redirect(`${path}&error=service`);
  redirect(`/creator/content/${content.id}?notice=created`);
}

export async function discardVideoDraft(data: FormData): Promise<never> {
  const id = field(data, "contentId");
  if (!isPositiveID(id)) redirect("/creator/content");
  const path = `/creator/content/${id}/discard`;
  const state = await getOwnedPlatform(path);
  if (state.status === "missing") redirect("/creator/new");
  if (state.status !== "ready") redirect(`${path}?error=${state.status === "forbidden" ? "forbidden" : "service"}`);
  if (state.platform.status !== "active") redirect(`${path}?error=forbidden`);
  const version = field(data, "version");
  if (!isPositiveID(version)) redirect(`${path}?error=invalid`);
  const response = await requestBackend(`/content/${id}`, { method: "DELETE", body: { expectedContentVersion: Number(version) } });
  if (response?.status !== 204) failure(response, path);
  redirect("/creator/content?notice=discarded");
}

export async function saveVideoDraft(data: FormData): Promise<never> {
  const id = field(data, "contentId");
  if (!isPositiveID(id)) redirect("/creator/content");
  const path = `/creator/content/${id}`;
  const state = await getOwnedPlatform(path);
  if (state.status === "missing") redirect("/creator/new");
  if (state.status !== "ready") redirect(`${path}?error=${state.status === "forbidden" ? "forbidden" : "service"}`);
  if (state.platform.status !== "active") redirect(`${path}?error=forbidden`);
  const version = field(data, "version");
  const title = field(data, "title").trim();
  const summary = field(data, "summary").trim();
  if (!isPositiveID(version) || Array.from(title).length < 1 || Array.from(title).length > 255 || title.includes("\0") || summary.includes("\0")) redirect(`${path}?error=invalid`);
  const body = { expectedContentVersion: Number(version), title, summary: summary || null };
  if (new TextEncoder().encode(JSON.stringify(body)).length > 64 * 1024) redirect(`${path}?error=invalid`);
  const response = await requestBackend(`/content/${id}`, { method: "PATCH", body });
  if (!response?.ok) failure(response, path);
  const content = await responseContent(response);
  if (!content || content.id !== Number(id) || content.platformId !== state.platform.id) redirect(`${path}?error=service`);
  redirect(`${path}?notice=saved`);
}
