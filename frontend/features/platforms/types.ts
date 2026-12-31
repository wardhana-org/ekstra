export interface PublicPlatform { id: number; name: string; slug: string; description: string | null; }
export interface Platform extends PublicPlatform { is_public: boolean; status: "active" | "inactive"; }
export type OwnedPlatformState = { status: "ready"; platform: Platform } | { status: "missing" } | { status: "forbidden" } | { status: "unavailable" };
export type PublicPlatformState = { status: "ready"; platform: PublicPlatform } | { status: "missing" } | { status: "unavailable" };
