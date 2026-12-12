import { NextResponse } from "next/server"
import { setSessionCookie } from "@/lib/auth-cookie"

export async function POST(req: Request) {
  const res = await fetch(`${process.env.API_URL}/auth/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: await req.text(),
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) return NextResponse.json(data, { status: res.status })

  await setSessionCookie(data.token)
  return NextResponse.json({ ok: true })
}
