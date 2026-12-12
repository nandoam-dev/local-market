import { NextResponse, type NextRequest } from "next/server"

export function proxy(req: NextRequest) {
  if (!req.cookies.get("token")) {
    const url = new URL("/masuk", req.url)
    url.searchParams.set("next", req.nextUrl.pathname)
    return NextResponse.redirect(url)
  }
}

export const config = { matcher: ["/dashboard/:path*"] }
