import type { Metadata } from "next";
import { notFound, redirect } from "next/navigation";
import type { AuthPageProps } from "@/features/auth/types";
import { getOwnedPlatform } from "@/features/platforms/api";
import { getVideoDraft } from "@/features/content/api";
import { discardVideoDraft } from "@/features/content/actions";
import { DraftFeedback, DraftProblem } from "@/features/content/components/draft-feedback";
import { isPositiveID } from "@/features/content/types";

export const metadata: Metadata = { title: "Discard video draft | Ekstra", robots: { index: false } };

interface DiscardProps extends AuthPageProps { params: Promise<{ contentId: string }>; }

export default async function DiscardDraftPage({ params, searchParams }: DiscardProps) {
  const { contentId } = await params;
  if (!isPositiveID(contentId)) notFound();
  const editor = `/creator/content/${contentId}`;
  const path = `${editor}/discard`;
  const state = await getOwnedPlatform(path);
  if (state.status === "missing") redirect("/creator/new");
  if (state.status !== "ready") return <><h1>Discard video draft</h1><DraftProblem status={state.status} retry={path} /></>;
  const result = await getVideoDraft(contentId, path);
  if (result.status !== "ready") return <><h1>Discard video draft</h1><DraftProblem status={result.status} retry={path} /></>;
  if (result.value.platformId !== state.platform.id) return <><h1>Discard video draft</h1><DraftProblem status="forbidden" retry={path} /></>;
  const query = await searchParams;
  return <>
    <h1>Discard video draft?</h1>
    <DraftFeedback error={query.error} />
    <p>This permanently removes “{result.value.title}” from your drafts.</p>
    {state.platform.status === "active" && result.value.status === "DRAFT" ? <form action={discardVideoDraft}>
      <input type="hidden" name="contentId" value={result.value.id} />
      <input type="hidden" name="version" value={result.value.version} />
      <button type="submit">Discard draft</button>
    </form> : <p role="alert">This draft is read-only.</p>}
    <p><a href={editor}>Keep draft</a></p>
  </>;
}
