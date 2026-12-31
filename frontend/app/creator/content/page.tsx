import type { Metadata } from "next";
import { redirect } from "next/navigation";
import type { AuthPageProps } from "@/features/auth/types";
import { getOwnedPlatform } from "@/features/platforms/api";
import { getVideoDrafts } from "@/features/content/api";
import { DraftFeedback, DraftProblem } from "@/features/content/components/draft-feedback";
import { isPositiveID } from "@/features/content/types";
import styles from "@/features/content/components/draft-list.module.scss";

export const metadata: Metadata = { title: "Video drafts | Ekstra", robots: { index: false } };

export default async function ContentPage({ searchParams }: AuthPageProps) {
  const path = "/creator/content";
  const state = await getOwnedPlatform(path);
  if (state.status === "missing") redirect("/creator/new");
  if (state.status !== "ready") return <><h1>Video drafts</h1><DraftProblem status={state.status} retry={path} /></>;
  const query = await searchParams;
  const before = typeof query.beforeId === "string" && isPositiveID(query.beforeId) ? query.beforeId : "";
  if (query.beforeId !== undefined && !before) redirect(path);
  const result = await getVideoDrafts(state.platform.id, before, path);
  if (result.status !== "ready") return <><h1>Video drafts</h1><DraftProblem status={result.status} retry={path} /></>;
  return <>
    <h1>Video drafts</h1>
    <DraftFeedback notice={query.notice} />
    <p>Platform drafts: {result.value.draftCount} / {result.value.draftLimit}</p>
    {state.platform.status !== "active" ? <p role="alert">This platform is inactive. You can read existing drafts, but cannot create, edit or discard them.</p> :
      result.value.draftCount >= result.value.draftLimit ? <p role="alert">Your platform has reached its draft limit. Discard an existing draft before creating another.</p> : <p><a href="/creator/content/new">New video</a></p>}
    {result.value.contents.length === 0 ? <p>No video drafts yet.</p> : <ul className={styles.drafts}>
      {result.value.contents.map((draft) => <li key={draft.id}><a href={`/creator/content/${draft.id}`}>{draft.title}</a><p>Draft · Version {draft.version}</p></li>)}
    </ul>}
    {result.value.nextCursor !== null && <p><a href={`${path}?beforeId=${result.value.nextCursor}`}>Older drafts</a></p>}
    {before && <p><a href={path}>Newest drafts</a></p>}
    <p><a href="/creator">Back to creator dashboard</a></p>
  </>;
}
