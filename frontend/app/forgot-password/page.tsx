import type { Metadata } from "next";

export const metadata: Metadata = { title: "Password help | Ekstra" };

export default function ForgotPasswordPage() {
  return <>
    <h1>Forgot your password?</h1>
    <p>Password reset is not available yet. You will need your current password to log in.</p>
    <p><a href="/login">Back to log in</a></p>
  </>;
}
