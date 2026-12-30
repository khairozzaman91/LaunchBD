import HomePage from "@/components/HomePage";

export const metadata = {
  title: "LaunchBD — Discover New Products, Startups & Ideas",
  description:
    "Explore innovative products, discover startups, and find useful tools. LaunchBD connects makers with people around the world.",
  alternates: {
    canonical: "https://launchbd.devhubs.workers.dev/",
  },
  openGraph: {
    title: "LaunchBD — Discover New Products, Startups & Ideas",
    description:
      "Explore innovative products, discover startups, and find useful tools around the world.",
    url: "https://launchbd.devhubs.workers.dev/",
    siteName: "LaunchBD",
    type: "website",
  },
};

export default function Page() {
  return <HomePage />;
}
