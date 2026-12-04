import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { getSession } from "@/features/auth/session";
import { logout } from "@/features/auth/actions";
import { getErrorMessage } from "@/features/auth/messages";
import type { AuthPageProps } from "@/features/auth/types";

export const metadata: Metadata = { title: "My account | Ekstra", robots: { index: false } };

export default async function AccountPage({ searchParams }: AuthPageProps) {
  const session = await getSession();
  if (session.status === "refresh") redirect("/session");
  if (session.status === "anonymous") redirect("/login");
  if (session.status === "unavailable") return <>
    <h1>My account</h1>
    <p role="alert">We cannot load your account right now. Your session has not been cleared.</p>
    <p><a href="/account">Try again</a></p>
  </>;
  const query = await searchParams;
  const error = getErrorMessage(query.error);
  return <>
    <h1>My account</h1>
    {error && <p role="alert">{error}</p>}
    <p>You are logged in as {session.user.username}.</p>
    <dl>
      <dt>Email</dt><dd>{session.user.email}</dd>
      <dt>Username</dt><dd>{session.user.username}</dd>
      <dt>Account status</dt><dd>{session.user.status}</dd>
    </dl>
    <form action={logout}><button type="submit">Log out</button></form>
    <p><a href="/creator">Creator dashboard</a></p>
    <p><a href="/">Back to home</a></p>
  </>;
}
