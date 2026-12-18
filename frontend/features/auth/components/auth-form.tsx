import { login, register } from "../actions";
import { MAX_USERNAME_LENGTH } from "../constants";

interface AuthFormProps { mode: "login" | "register"; next?: string; }

export function AuthForm({ mode, next = "/account" }: AuthFormProps) {
  const creating = mode === "register";
  return <form action={creating ? register : login}>
    <input type="hidden" name="next" value={next} />
    <p>
      <label htmlFor="email">Email</label>
      <input id="email" name="email" type="email" autoComplete="email" maxLength={255} required />
    </p>
    {creating && <p>
      <label htmlFor="username">Username</label>
      <input id="username" name="username" autoComplete="username" aria-describedby="username-help" required />
      <small id="username-help">Maximum {MAX_USERNAME_LENGTH} characters.</small>
    </p>}
    <p>
      <label htmlFor="password">Password</label>
      <input id="password" name="password" type="password" autoComplete={creating ? "new-password" : "current-password"}
        minLength={creating ? 12 : undefined} maxLength={1024} aria-describedby={creating ? "password-help" : undefined} required />
      {creating && <small id="password-help">At least 12 characters. Maximum 1,024 bytes.</small>}
    </p>
    {creating && <p>
      <label htmlFor="confirm-password">Confirm password</label>
      <input id="confirm-password" name="confirmPassword" type="password" autoComplete="new-password" maxLength={1024} required />
    </p>}
    <button type="submit">{creating ? "Create account" : "Log in"}</button>
  </form>;
}
