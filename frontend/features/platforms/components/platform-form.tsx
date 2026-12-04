import { createPlatform, savePlatform } from "../actions";
import type { Platform } from "../types";

export function PlatformForm({ platform }: { platform?: Platform }) {
  return <form action={platform ? savePlatform : createPlatform}>
    <p><label htmlFor="platform-name">Platform name</label>
      <input id="platform-name" name="name" required maxLength={255} defaultValue={platform?.name} /></p>
    {!platform && <p><label htmlFor="platform-slug">Platform address</label>
      <input id="platform-slug" name="slug" required maxLength={255} pattern="[A-Za-z0-9]+(-[A-Za-z0-9]+)*" aria-describedby="slug-help" />
      <small id="slug-help">Your address will be /p/your-slug. Use letters, numbers, and single hyphens. Letters become lowercase. This address cannot be changed after creation.</small></p>}
    <p><label htmlFor="platform-description">Description (optional)</label>
      <textarea id="platform-description" name="description" rows={6} defaultValue={platform?.description ?? ""} /></p>
    <p>Descriptions are plain text. The submitted details must fit within 64 KiB.</p>
    <button type="submit">{platform ? "Save details" : "Create platform"}</button>
  </form>;
}
