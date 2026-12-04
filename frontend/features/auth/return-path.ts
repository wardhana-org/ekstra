// Only allow existing local destinations, never user-supplied origins.
const returnPaths = new Set(["/", "/account", "/creator", "/creator/new", "/creator/settings"]);

export function getReturnPath(value: unknown): string {
  return typeof value === "string" && returnPaths.has(value) ? value : "/account";
}

export function withReturnPath(path: string, value: unknown): string {
  const next = getReturnPath(value);
  return next === "/account" ? path : `${path}${path.includes("?") ? "&" : "?"}next=${encodeURIComponent(next)}`;
}
