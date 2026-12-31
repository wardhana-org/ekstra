import type { Metadata } from "next";
import { randomUUID } from "node:crypto";
import { redirect } from "next/navigation";
import type { AuthPageProps } from "@/features/auth/types";
import { getOwnedPlatform } from "@/features/platforms/api";
import { createVideoDraft } from "@/features/content/actions";
import { DraftFeedback, DraftProblem } from "@/features/content/components/draft-feedback";
import { isComposeKey } from "@/features/content/types";
import { getVideoDrafts } from "@/features/content/api";

export const metadata: Metadata = { title: "New video draft | Ekstra", robots: { index: false } };

export default async function NewVideoPage({ searchParams }: AuthPageProps) {
  const query = await searchParams;
  const key = isComposeKey(query.compose) ? query.compose : null;
  const path = `/creator/content/new${key ? `?compose=${key}` : ""}`;
  const state = await getOwnedPlatform(path);
  if (state.status === "missing") redirect("/creator/new");
  if (state.status !== "ready") return <><h1>New video draft</h1><DraftProblem status={state.status} retry={path} /></>;
  if (state.platform.status !== "active") return <><h1>New video draft</h1><p role="alert">This platform is inactive and read-only.</p><p><a href="/creator/content">Back to content</a></p></>;
  if (!key) redirect(`/creator/content/new?compose=${randomUUID()}`);
  const drafts = await getVideoDrafts(state.platform.id, "", path);
  if (drafts.status !== "ready") return <><h1>New video draft</h1><DraftProblem status={drafts.status} retry={path} /></>;
  return <>
    <h1>New video draft</h1>
    <DraftFeedback error={query.error} />
    <p>Platform drafts: {drafts.value.draftCount} / {drafts.value.draftLimit}</p>
    <p>Create a private draft, then add its title and summary.</p>
    <p>Video uploads are not available yet.</p>
    {drafts.value.draftCount >= drafts.value.draftLimit ? <p role="alert">Discard an existing draft before creating another.</p> : <form action={createVideoDraft}>
      <input type="hidden" name="compose" value={key} />
      <button type="submit">Create video draft</button>
    </form>}
    <p><a href="/creator/content">Back to content</a></p>
  </>;
}
