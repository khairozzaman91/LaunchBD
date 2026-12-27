"use client";
import Link from "next/link";
export default function SiteFooter() {
  return (
    <footer className="site-footer">
      <div className="container footer-inner">
        <Link href="/" className="brand footer-brand">
          <span className="brand-mark">✦</span>
          <span>
            Launch<span className="brand-accent">BD</span>
          </span>
        </Link>
        <p>Discover useful products. Support great makers.</p>
        <div className="footer-links">
          <Link href="/explore">Explore</Link>
          <Link href="/leaderboard">Leaderboard</Link>
          <Link href="/submit">Submit</Link>
          <Link href="/about">About</Link>
        </div>
        <small>
          © {new Date().getFullYear()} LaunchBD. Built for discovery.
        </small>
      </div>
    </footer>
  );
}
