import type { Metadata } from "next";
import { redirect } from "next/navigation";
import type { AuthPageProps } from "@/features/auth/types";
import { getOwnedPlatform } from "@/features/platforms/api";
import { PlatformAccessProblem, PlatformFeedback } from "@/features/platforms/components/platform-feedback";
import { PlatformForm } from "@/features/platforms/components/platform-form";

export const metadata: Metadata = { title: "Create platform | Ekstra", robots: { index: false } };

export default async function NewPlatformPage({ searchParams }: AuthPageProps) {
  const state = await getOwnedPlatform("/creator/new");
  if (state.status === "ready") redirect("/creator");
  if (state.status === "unavailable" || state.status === "forbidden") return <><h1>Create platform</h1><PlatformAccessProblem status={state.status} retry="/creator/new" /></>;
  const query = await searchParams;
  return <>
    <h1>Create platform</h1>
    <p>Your platform starts private. You can make it public in settings when you are ready.</p>
    <PlatformFeedback error={query.error} />
    <PlatformForm />
    <p><a href="/creator">Back to creator dashboard</a></p>
  </>;
}
