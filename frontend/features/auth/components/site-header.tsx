import { getSession } from "../session";
import { logout } from "../actions";

export async function SiteHeader() {
  const session = await getSession();
  return <header>
    <p><a href="/">Ekstra</a></p>
    <nav aria-label="Main navigation"><ul>
      <li><a href="/">Home</a></li>
      {session.status === "authenticated" ? <>
        <li><a href="/account">My account</a></li>
        <li><a href="/creator">Creator dashboard</a></li>
        <li><form action={logout}><button type="submit">Log out</button></form></li>
      </> : <>
        <li><a href="/login">Log in</a></li>
        <li><a href="/register">Create account</a></li>
        {session.status === "refresh" && <li><a href="/session">Continue session</a></li>}
      </>}
    </ul></nav>
  </header>;
}
