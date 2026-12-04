export default function HomePage() {
  return <>
    <h1>A home for your creative work</h1>
    <p>Ekstra brings creators and the people who support their work together.</p>
    <p><a href="/register">Create an account</a> or <a href="/login">log in</a>.</p>
    <section aria-labelledby="creators">
      <h2 id="creators">For creators</h2>
      <p>Build a space for your articles, videos, images, and other creative work.</p>
    </section>
    <section aria-labelledby="members">
      <h2 id="members">For members</h2>
      <p>Stay connected to the creators and work you care about.</p>
    </section>
    <section aria-labelledby="getting-started">
      <h2 id="getting-started">Getting started</h2>
      <p>You can create an account, set up your creator platform, and launch its public page today.
        Content publishing and memberships are coming next.</p>
    </section>
  </>;
}
