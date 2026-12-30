export default function robots() {
  return {
    rules: {
      userAgent: "*",
      allow: "/",
    },
    sitemap: "https://launchbd.devhubs.workers.dev/sitemap.xml",
  };
}
