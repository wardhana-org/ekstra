import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { getSession } from "@/features/auth/session";
import { refreshSession } from "@/features/auth/actions";
import { AutoSubmit } from "@/features/auth/components/auto-submit";
import { getReturnPath, withReturnPath } from "@/features/auth/return-path";
import { getErrorMessage } from "@/features/auth/messages";
import type { AuthPageProps } from "@/features/auth/types";

export const metadata: Metadata = { title: "Continue session | Ekstra", robots: { index: false } };

export default async function SessionPage({ searchParams }: AuthPageProps) {
  const query = await searchParams;
  const next = getReturnPath(query.next);
  const session = await getSession();
  if (session.status === "authenticated") redirect(next);
  if (session.status === "anonymous") redirect(withReturnPath("/login?notice=expired", next));
  const error = getErrorMessage(query.error) ?? (session.status === "unavailable" ? getErrorMessage("service") : undefined);
  return <>
    <h1>Continue your session</h1>
    {error ? <p role="alert">{error}</p> : <p>Restoring your session. If this does not happen automatically, continue below.</p>}
    <form id="refresh-session" action={refreshSession}>
      <input type="hidden" name="next" value={next} />
      <button type="submit">Continue session</button>
    </form>
    {!error && <AutoSubmit formId="refresh-session" />}
    <p><a href="/">Back to home</a></p>
  </>;
}
