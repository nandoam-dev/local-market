import { cookies } from "next/headers"

export async function setSessionCookie(token: string) {
  ;(await cookies()).set("token", token, {
    httpOnly: true,
    sameSite: "lax",
    secure: process.env.NODE_ENV === "production",
    path: "/",
    maxAge: 60 * 60 * 24 * 7, // match your JWT expiry
  })
}