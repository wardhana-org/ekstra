import "server-only";
import { redirect } from "next/navigation";
import { requestBackend } from "@/lib/backend";
import { withReturnPath } from "@/features/auth/return-path";
import type { ContentDraft, ContentResult, DraftPage } from "./types";

function isContent(value: unknown): value is ContentDraft {
  if (!value || typeof value !== "object") return false;
  return "id" in value && typeof value.id === "number" && Number.isSafeInteger(value.id) && value.id > 0 &&
    "platformId" in value && typeof value.platformId === "number" && Number.isSafeInteger(value.platformId) && value.platformId > 0 &&
    "contentType" in value && value.contentType === "VIDEO" &&
    "title" in value && typeof value.title === "string" && "slug" in value && typeof value.slug === "string" &&
    "summary" in value && (value.summary === null || typeof value.summary === "string") &&
    "status" in value && typeof value.status === "string" &&
    "version" in value && typeof value.version === "number" && Number.isSafeInteger(value.version) && value.version > 0 &&
    "createdAt" in value && typeof value.createdAt === "string" && "updatedAt" in value && typeof value.updatedAt === "string";
}

export async function responseContent(response: Response): Promise<ContentDraft | null> {
  try {
    const body: unknown = await response.json();
    if (body && typeof body === "object" && "content" in body && isContent(body.content)) return body.content;
  } catch { /* Malformed upstream responses remain unconfirmed; never mint a new compose key. */ }
  return null;
}

function problem(response: Response | null, path: string): ContentResult<never> | null {
  if (response?.status === 401) redirect(withReturnPath("/session", path));
  if (response?.status === 403) return { status: "forbidden" };
  if (response?.status === 404) return { status: "missing" };
  if (!response?.ok) return { status: "unavailable" };
  return null;
}

export async function getVideoDraft(contentID: string, path: string): Promise<ContentResult<ContentDraft>> {
  const response = await requestBackend(`/content/${contentID}`);
  const failed = problem(response, path);
  if (failed) return failed;
  const content = await responseContent(response!);
  return content && String(content.id) === contentID ? { status: "ready", value: content } : { status: "unavailable" };
}

export async function getVideoDrafts(platformID: number, beforeID: string, path: string): Promise<ContentResult<DraftPage>> {
  const response = await requestBackend(`/platforms/${platformID}/content${beforeID ? `?beforeId=${beforeID}` : ""}`);
  const failed = problem(response, path);
  if (failed) return failed;
  try {
    const body: unknown = await response!.json();
    if (body && typeof body === "object" && "contents" in body && Array.isArray(body.contents) && body.contents.every(isContent) &&
      body.contents.length <= 20 && body.contents.every((c) => c.platformId === platformID && c.status === "DRAFT") &&
      "nextCursor" in body && (body.nextCursor === null || typeof body.nextCursor === "number" && Number.isSafeInteger(body.nextCursor) && body.nextCursor > 0) &&
      "draftCount" in body && typeof body.draftCount === "number" && Number.isSafeInteger(body.draftCount) && body.draftCount >= 0 &&
      "draftLimit" in body && typeof body.draftLimit === "number" && Number.isSafeInteger(body.draftLimit) && body.draftLimit > 0) {
      return { status: "ready", value: { contents: body.contents, nextCursor: body.nextCursor, draftCount: body.draftCount, draftLimit: body.draftLimit } };
    }
  } catch { /* Invalid JSON is not an empty list. */ }
  return { status: "unavailable" };
}
