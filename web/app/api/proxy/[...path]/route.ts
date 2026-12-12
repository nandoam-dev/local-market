import { cookies } from "next/headers"

async function handler(
  req: Request,
  { params }: { params: Promise<{ path: string[] }> }
) {
  const { path } = await params
  const url = new URL(req.url)
  const token = (await cookies()).get("token")?.value

  const headers = new Headers()
  const ct = req.headers.get("content-type")
  if (ct) headers.set("Content-Type", ct)
  if (token) headers.set("Authorization", `Bearer ${token}`)

  const upstream = await fetch(
    `${process.env.API_URL}/${path.join("/")}${url.search}`,
    {
      method: req.method,
      headers,
      body: ["GET", "HEAD"].includes(req.method) ? undefined : await req.text(),
    }
  )
  return new Response(upstream.body, {
    status: upstream.status,
    headers: {
      "Content-Type":
        upstream.headers.get("content-type") ?? "application/json",
    },
  })
}
export {
  handler as GET,
  handler as POST,
  handler as PUT,
  handler as PATCH,
  handler as DELETE,
}
