export const metadata = { title: "About LaunchBD" };
export default function AboutPage() {
  return (
    <main className="container page-main">
      <div className="page-intro">
        <span className="eyebrow">About us</span>
        <h1>Good ideas deserve to be discovered.</h1>
        <p className="muted intro-copy">
          LaunchBD is a simple place to discover useful products, share what you
          are building, and support makers through community upvotes.
        </p>
      </div>
      <section className="about-grid">
        <article className="info-card">
          <div className="feature-icon">⌕</div>
          <h3>Discover</h3>
          <p>
            Explore products and find tools or ideas that make your work and
            everyday life better.
          </p>
        </article>
        <article className="info-card">
          <div className="feature-icon">↗</div>
          <h3>Launch</h3>
          <p>
            Share your product with the community. Product submissions are
            publicly discoverable.
          </p>
        </article>
        <article className="info-card">
          <div className="feature-icon">▲</div>
          <h3>Support</h3>
          <p>
            Upvote products you like and help the community discover what is
            useful.
          </p>
        </article>
      </section>
    </main>
  );
}
