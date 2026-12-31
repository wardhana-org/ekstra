import type { ContentProblem } from "../types";

const errors: Record<string, string> = {
  service: "We could not confirm your draft operation. Retry creation with the same form, or reload an existing draft before saving again.",
  invalid: "Check your draft details. The title must contain 1–255 characters and the request must fit the allowed size.",
  conflict: "This draft changed or the operation conflicts with its current state. Reload the latest draft and review it before saving again.",
  forbidden: "This operation is not available for your account or platform.",
  missing: "This draft is no longer available.",
  limit: "Your platform has reached its draft limit. Discard an existing draft before creating another.",
};

export function DraftFeedback({ error, notice }: { error?: string | string[]; notice?: string | string[] }) {
  return <>
    {typeof error === "string" && errors[error] && <p role="alert">{errors[error]}</p>}
    {notice === "created" && <p role="status">Your video draft was created.</p>}
    {notice === "saved" && <p role="status">Your draft details were saved.</p>}
    {notice === "discarded" && <p role="status">Your draft was discarded.</p>}
  </>;
}

export function DraftProblem({ status, retry }: { status: ContentProblem; retry: string }) {
  return <>
    <p role="alert">{status === "missing" ? "This draft is no longer available." : status === "forbidden" ? "You cannot access this draft." : "We cannot load your drafts right now. Your session has been preserved."}</p>
    {status === "unavailable" && <p><a href={retry}>Try again</a></p>}
    <p><a href="/creator/content">Back to content</a></p>
  </>;
}
