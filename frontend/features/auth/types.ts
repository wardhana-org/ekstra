export interface User {
  id: number;
  email: string;
  username: string;
  status: string;
}

export type Session =
  | { status: "authenticated"; user: User }
  | { status: "anonymous" }
  | { status: "refresh" }
  | { status: "unavailable" };

export interface AuthPageProps {
  searchParams: Promise<Record<string, string | string[] | undefined>>;
}
