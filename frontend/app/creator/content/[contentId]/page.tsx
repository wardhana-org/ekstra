import type { Metadata } from "next";
import { notFound, redirect } from "next/navigation";
import type { AuthPageProps } from "@/features/auth/types";
import { getOwnedPlatform } from "@/features/platforms/api";
import { getVideoDraft } from "@/features/content/api";
import { saveVideoDraft } from "@/features/content/actions";
import { DraftFeedback, DraftProblem } from "@/features/content/components/draft-feedback";
import { isPositiveID } from "@/features/content/types";
import styles from "@/features/content/components/draft-list.module.scss";

export const metadata: Metadata = { title: "Video draft | Ekstra", robots: { index: false } };

interface DraftPageProps extends AuthPageProps { params: Promise<{ contentId: string }>; }

export default async function VideoDraftPage({ params, searchParams }: DraftPageProps) {
  const { contentId } = await params;
  if (!isPositiveID(contentId)) notFound();
  const path = `/creator/content/${contentId}`;
  const state = await getOwnedPlatform(path);
  if (state.status === "missing") redirect("/creator/new");
  if (state.status !== "ready") return <><h1>Video draft</h1><DraftProblem status={state.status} retry={path} /></>;
  const result = await getVideoDraft(contentId, path);
  if (result.status !== "ready") return <><h1>Video draft</h1><DraftProblem status={result.status} retry={path} /></>;
  const draft = result.value;
  if (draft.platformId !== state.platform.id) return <><h1>Video draft</h1><DraftProblem status="forbidden" retry={path} /></>;
  const query = await searchParams;
  return <>
    <h1>Video draft</h1>
    <DraftFeedback error={query.error} notice={query.notice} />
    <p>Draft address: {draft.slug} · Version {draft.version}</p>
    {state.platform.status === "active" && draft.status === "DRAFT" ? <form action={saveVideoDraft}>
      <input type="hidden" name="contentId" value={draft.id} />
      <input type="hidden" name="version" value={draft.version} />
      <p><label htmlFor="draft-title">Title</label><input id="draft-title" name="title" defaultValue={draft.title} required aria-describedby="title-help" /><small id="title-help">1–255 characters.</small></p>
      <p><label htmlFor="draft-summary">Summary (optional)</label><textarea id="draft-summary" name="summary" rows={6} defaultValue={draft.summary ?? ""} /></p>
      <button type="submit">Save draft</button>
    </form> : <>
      <p role="alert">This draft is read-only.</p>
      <h2>{draft.title}</h2><p className={styles.summary}>{draft.summary}</p>
    </>}
    <h2>Video</h2><p>Video uploads are not available yet.</p>
    {state.platform.status === "active" && draft.status === "DRAFT" && <p><a href={`${path}/discard`}>Discard draft</a></p>}
    <p><a href={path}>Reload latest draft</a></p>
    <p><a href="/creator/content">Back to content</a></p>
  </>;
}
