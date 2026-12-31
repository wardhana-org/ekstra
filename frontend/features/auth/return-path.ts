// Only allow existing local destinations, never user-supplied origins.
const returnPaths = new Set(["/", "/account", "/creator", "/creator/new", "/creator/settings", "/creator/content", "/creator/content/new"]);

export function getReturnPath(value: unknown): string {
  if (typeof value !== "string") return "/account";
  if (returnPaths.has(value)) return value;
  if (/^\/creator\/content\/[1-9][0-9]*(?:\/discard)?$/.test(value) && Number.isSafeInteger(Number(value.split("/")[3]))) return value;
  if (/^\/creator\/content\/new\?compose=[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/.test(value)) return value;
  return "/account";
}

export function withReturnPath(path: string, value: unknown): string {
  const next = getReturnPath(value);
  return next === "/account" ? path : `${path}${path.includes("?") ? "&" : "?"}next=${encodeURIComponent(next)}`;
}
