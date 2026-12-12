import { NextResponse } from "next/server"
import { setSessionCookie } from "@/lib/auth-cookie"

const API = process.env.API_URL

async function post(path: string, body: string) {
  const res = await fetch(`${API}${path}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body,
  })
  const data = await res.json().catch(() => ({}))
  return { res, data }
}

export async function POST(req: Request) {
  const raw = await req.text()
  const { res, data } = await post("/auth/register", raw)
  if (!res.ok) return NextResponse.json(data, { status: res.status })

  let token: string | undefined = data.token
  if (!token) {
    // register didn't return a token: log in with the same credentials
    const { email, password } = JSON.parse(raw)
    const login = await post("/auth/login", JSON.stringify({ email, password }))
    if (!login.res.ok)
      return NextResponse.json(login.data, { status: login.res.status })
    token = login.data.token
  }

  await setSessionCookie(token!)
  return NextResponse.json({ ok: true }, { status: 201 })
}
