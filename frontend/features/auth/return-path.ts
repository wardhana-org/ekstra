// Only allow existing local destinations, never user-supplied origins.
export function getReturnPath(value: unknown): string {
  return value === "/" || value === "/account" ? value : "/account";
}
