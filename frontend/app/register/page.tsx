import type { Metadata } from "next";
import { AuthForm } from "@/features/auth/components/auth-form";
import { checkAuthPage } from "@/features/auth/session";
import { getErrorMessage } from "@/features/auth/messages";
import type { AuthPageProps } from "@/features/auth/types";
import { getReturnPath, withReturnPath } from "@/features/auth/return-path";

export const metadata: Metadata = { title: "Create account | Ekstra" };

export default async function RegisterPage({ searchParams }: AuthPageProps) {
  const query = await searchParams;
  const next = getReturnPath(query.next);
  const session = await checkAuthPage(next);
  const error = getErrorMessage(query.error) ?? (session.status === "unavailable" ? getErrorMessage("service") : undefined);
  return <>
    <h1>Create an account</h1>
    {error && <p role="alert">{error}</p>}
    <AuthForm mode="register" next={next} />
    <p>Already have an account? <a href={withReturnPath("/login", next)}>Log in</a>.</p>
  </>;
}
