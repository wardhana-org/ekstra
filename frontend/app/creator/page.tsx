import type { Metadata } from "next";
import type { AuthPageProps } from "@/features/auth/types";
import { getOwnedPlatform } from "@/features/platforms/api";
import { PlatformAccessProblem, PlatformFeedback } from "@/features/platforms/components/platform-feedback";
import { PlatformProfile } from "@/features/platforms/components/platform-profile";

export const metadata: Metadata = { title: "Creator dashboard | Ekstra", robots: { index: false } };

export default async function CreatorPage({ searchParams }: AuthPageProps) {
  const state = await getOwnedPlatform("/creator");
  if (state.status === "unavailable" || state.status === "forbidden") return <><h1>Creator dashboard</h1><PlatformAccessProblem status={state.status} retry="/creator" /></>;
  if (state.status === "missing") return <>
    <h1>Creator dashboard</h1><p>You do not own a creator platform yet. Each account can own one platform.</p>
    <p><a href="/creator/new">Create platform</a></p>
  </>;
  const { platform } = state;
  const query = await searchParams;
  return <>
    <h1>Creator dashboard</h1>
    <PlatformFeedback error={query.error} notice={query.notice} />
    <dl><dt>Visibility</dt><dd>{platform.is_public ? "Public" : "Private"}</dd><dt>Status</dt><dd>{platform.status}</dd>
      <dt>Permanent address</dt><dd>/p/{platform.slug}</dd></dl>
    {platform.status !== "active" && <p role="alert">This platform is read-only and its public page is unavailable.</p>}
    <p><a href="/creator/settings">Platform settings</a></p>
    <p><a href="/creator/content">Content</a></p>
    {platform.is_public && platform.status === "active" && <p><a href={`/p/${platform.slug}`}>View public page</a></p>}
    <h2>Profile preview</h2>
    <PlatformProfile platform={platform} />
  </>;
}
