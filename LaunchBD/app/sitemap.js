export default function sitemap() {
  return [
    {
      url: "https://launchbd.devhubs.workers.dev",
      lastModified: new Date(),
      changeFrequency: "daily",
      priority: 1,
    },
    {
      url: "https://launchbd.devhubs.workers.dev/explore",
      lastModified: new Date(),
      changeFrequency: "daily",
      priority: 0.8,
    },
    {
      url: "https://launchbd.devhubs.workers.dev/submit",
      lastModified: new Date(),
      changeFrequency: "monthly",
      priority: 0.6,
    },
  ];
}
