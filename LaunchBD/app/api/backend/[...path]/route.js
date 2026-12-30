const BACKEND = (
  process.env.BACKEND_API_URL || "https://launchbd.onrender.com"
).replace(/\/$/, "");

async function proxy(request, context) {
  const { path = [] } = await context.params;
  const incoming = new URL(request.url);
  const target = `${BACKEND}/${path.join("/")}${incoming.search}`;
  const headers = new Headers();
  const contentType = request.headers.get("content-type");
  if (contentType) headers.set("content-type", contentType);
  const clientIP = request.headers.get("cf-connecting-ip");
  if (clientIP) headers.set("x-client-ip", clientIP);
  const init = { method: request.method, headers, cache: "no-store" };
  if (!["GET", "HEAD"].includes(request.method))
    init.body = await request.arrayBuffer();

  try {
    const response = await fetch(target, init);
    const body = await response.arrayBuffer();
    const outHeaders = new Headers();
    const responseType = response.headers.get("content-type");
    if (responseType) outHeaders.set("content-type", responseType);

    return new Response(body, { status: response.status, headers: outHeaders });
  } catch {
    return Response.json(
      {
        error:
          "Could not connect to LaunchBD API. Make sure the Go backend is running.",
      },
      { status: 502 },
    );
  }
}
export const GET = proxy;
export const POST = proxy;
