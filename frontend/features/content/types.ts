export interface ContentDraft {
  id: number;
  platformId: number;
  contentType: "VIDEO";
  title: string;
  slug: string;
  summary: string | null;
  status: string;
  version: number;
  createdAt: string;
  updatedAt: string;
}

export interface DraftPage { contents: ContentDraft[]; nextCursor: number | null; draftCount: number; draftLimit: number; }
export type ContentProblem = "unavailable" | "forbidden" | "missing";
export type ContentResult<T> = { status: "ready"; value: T } | { status: ContentProblem };

export function isPositiveID(value: string): boolean {
  return /^[1-9][0-9]*$/.test(value) && Number.isSafeInteger(Number(value));
}

export function isComposeKey(value: unknown): value is string {
  return typeof value === "string" && /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/.test(value);
}
