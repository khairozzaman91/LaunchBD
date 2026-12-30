import "./globals.css";
import SiteHeader from "@/components/SiteHeader";
import SiteFooter from "@/components/SiteFooter";

export const metadata = {
  title: {
    default: "LaunchBD — Discover. Launch. Grow.",
    template: "%s | LaunchBD",
  },
  description:
    "Discover useful products, explore fresh ideas, and support the makers building tomorrow.",
  verification: {
    google: "7V7R_EKjQQ81riV5nA1yq65bGDX9J5gDbnf2cIRbW2I",
  },
};

export default function RootLayout({ children }) {
  return (
    <html lang="en">
      <body>
        <SiteHeader />
        {children}
        <SiteFooter />
      </body>
    </html>
  );
}
