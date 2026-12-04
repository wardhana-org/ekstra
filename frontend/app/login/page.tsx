import type { Metadata } from "next";
import { AuthForm } from "@/features/auth/components/auth-form";
import { checkAuthPage } from "@/features/auth/session";
import { getErrorMessage, getNotice } from "@/features/auth/messages";
import type { AuthPageProps } from "@/features/auth/types";
import { getReturnPath, withReturnPath } from "@/features/auth/return-path";

export const metadata: Metadata = { title: "Log in | Ekstra" };

export default async function LoginPage({ searchParams }: AuthPageProps) {
  const query = await searchParams;
  const next = getReturnPath(query.next);
  const session = await checkAuthPage(next);
  const error = getErrorMessage(query.error) ?? (session.status === "unavailable" ? getErrorMessage("service") : undefined);
  const notice = getNotice(query.notice);
  return <>
    <h1>Log in</h1>
    {error && <p role="alert">{error}</p>}
    {notice && <p role="status">{notice}</p>}
    <AuthForm mode="login" next={next} />
    <p>New to Ekstra? <a href={withReturnPath("/register", next)}>Create an account</a>.</p>
    <p><a href="/forgot-password">Forgot your password?</a></p>
  </>;
}
