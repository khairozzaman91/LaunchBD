"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { Rocket, Menu, X } from "lucide-react";
import { useState } from "react";

export default function SiteHeader() {
  const pathname = usePathname();
  const [open, setOpen] = useState(false);
  const links = [
    ["Explore", "/explore"],
    ["Leaderboard", "/leaderboard"],
    ["About", "/about"],
  ];
  return (
    <header className="site-header">
      <div className="container nav-wrap">
        <Link href="/" className="brand" onClick={() => setOpen(false)}>
          <span className="brand-mark">
            <Rocket size={19} />
          </span>
          <span>
            Launch<span className="brand-accent">BD</span>
          </span>
        </Link>
        <button
          className="mobile-menu"
          aria-label="Toggle navigation"
          onClick={() => setOpen(!open)}
        >
          {open ? <X /> : <Menu />}
        </button>
        <nav className={`nav-links ${open ? "nav-open" : ""}`}>
          {links.map(([label, href]) => (
            <Link
              key={href}
              href={href}
              className={pathname === href ? "active" : ""}
              onClick={() => setOpen(false)}
            >
              {label}
            </Link>
          ))}
          <Link
            href="/submit"
            className="btn btn-primary nav-submit"
            onClick={() => setOpen(false)}
          >
            Submit product <span>↗</span>
          </Link>
        </nav>
      </div>
    </header>
  );
}
