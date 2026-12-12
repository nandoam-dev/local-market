import { redirect } from "next/navigation"

import { getMe } from "@/lib/session"
import { safeNext } from "@/lib/safe-next"
import { AuthForm } from "@/components/auth/auth-form"

export const metadata = { title: "Masuk" }

export default async function MasukPage({
  searchParams,
}: {
  searchParams: Promise<{ next?: string }>
}) {
  const { next } = await searchParams
  if (await getMe()) redirect(safeNext(next))

  return (
    <div className="mx-auto max-w-sm space-y-6 py-8">
      <div className="space-y-1">
        <h1 className="text-2xl font-semibold tracking-tight">Masuk</h1>
        <p className="text-sm text-muted-foreground">
          Masuk untuk berbelanja atau mengelola toko Anda.
        </p>
      </div>
      <AuthForm mode="login" next={safeNext(next)} />
    </div>
  )
}
