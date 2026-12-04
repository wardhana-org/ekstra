import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { getPublicPlatform } from "@/features/platforms/api";
import { PlatformProfile } from "@/features/platforms/components/platform-profile";

export const metadata: Metadata = { title: "Creator platform | Ekstra" };

export default async function PublicPlatformPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const state = await getPublicPlatform(slug);
  if (state.status === "missing") notFound();
  if (state.status === "unavailable") return <><h1>Platform temporarily unavailable</h1>
    <p role="alert">We cannot load this platform right now. Please try again.</p><p><a href={`/p/${encodeURIComponent(slug)}`}>Try again</a></p></>;
  return <PlatformProfile platform={state.platform} headingLevel={1} />;
}
