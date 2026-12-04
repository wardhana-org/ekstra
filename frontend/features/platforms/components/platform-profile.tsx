import type { PublicPlatform } from "../types";

export function PlatformProfile({ platform, headingLevel = 2 }: { platform: PublicPlatform; headingLevel?: 1 | 2 }) {
  const Heading = headingLevel === 1 ? "h1" : "h2";
  return <section aria-label="Platform profile">
    <Heading>{platform.name}</Heading>
    {platform.description ? platform.description.split(/\r?\n/).map((line, index) => <p key={index}>{line}</p>) : <p>No description yet.</p>}
  </section>;
}
