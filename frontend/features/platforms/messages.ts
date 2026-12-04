const errors: Record<string, string> = {
  invalid: "Enter a name of 1–255 characters and a slug using letters, numbers, and single hyphens. The request must fit within 64 KiB.",
  slug: "That platform address is already in use. Choose another.",
  service: "We cannot reach the platform service right now. Please try again.",
  forbidden: "This platform cannot be changed right now. An active account and active platform are required.",
};
export function platformError(value: unknown): string | undefined {
  return typeof value === "string" && Object.hasOwn(errors, value) ? errors[value] : undefined;
}
export function platformNotice(value: unknown): string | undefined {
  if (value === "created") return "Your platform was created privately.";
  if (value === "saved") return "Your platform details were saved.";
  if (value === "public") return "Your platform is now public.";
  if (value === "private") return "Your platform is now private.";
  if (value === "exists") return "You already own a platform.";
}
