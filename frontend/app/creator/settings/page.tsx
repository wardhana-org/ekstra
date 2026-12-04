import type { Metadata } from "next";
import { redirect } from "next/navigation";
import type { AuthPageProps } from "@/features/auth/types";
import { getOwnedPlatform } from "@/features/platforms/api";
import { makePlatformPrivate, makePlatformPublic } from "@/features/platforms/actions";
import { PlatformAccessProblem, PlatformFeedback } from "@/features/platforms/components/platform-feedback";
import { PlatformForm } from "@/features/platforms/components/platform-form";
import { PlatformProfile } from "@/features/platforms/components/platform-profile";

export const metadata: Metadata = { title: "Platform settings | Ekstra", robots: { index: false } };

export default async function PlatformSettingsPage({ searchParams }: AuthPageProps) {
  const state = await getOwnedPlatform("/creator/settings");
  if (state.status === "missing") redirect("/creator/new");
  if (state.status === "unavailable" || state.status === "forbidden") return <><h1>Platform settings</h1><PlatformAccessProblem status={state.status} retry="/creator/settings" /></>;
  const { platform } = state;
  const query = await searchParams;
  return <>
    <h1>Platform settings</h1>
    <PlatformFeedback error={query.error} notice={query.notice} />
    <p>Permanent address: /p/{platform.slug}</p>
    {platform.status === "active" ? <>
      <PlatformForm platform={platform} />
      <h2>Public visibility</h2>
      <p>Your platform is {platform.is_public ? "public" : "private"}. Visibility changes use the saved details.</p>
      <form action={platform.is_public ? makePlatformPrivate : makePlatformPublic}>
        <button type="submit">{platform.is_public ? "Make private" : "Make public"}</button>
      </form>
    </> : <><p role="alert">This platform is read-only and its public page is unavailable.</p><PlatformProfile platform={platform} /></>}
    <p><a href="/creator">Back to creator dashboard</a></p>
  </>;
}
