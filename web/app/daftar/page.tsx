import { redirect } from "next/navigation"

import { getMe } from "@/lib/session"
import { safeNext } from "@/lib/safe-next"
import { AuthForm } from "@/components/auth/auth-form"

export const metadata = { title: "Daftar" }

export default async function DaftarPage({
  searchParams,
}: {
  searchParams: Promise<{ next?: string }>
}) {
  const { next } = await searchParams
  if (await getMe()) redirect(safeNext(next))

  return (
    <div className="mx-auto max-w-sm space-y-6 py-8">
      <div className="space-y-1">
        <h1 className="text-2xl font-semibold tracking-tight">Buat akun</h1>
        <p className="text-sm text-muted-foreground">
          Gratis. Anda bisa membuka toko kapan saja setelah mendaftar.
        </p>
      </div>
      <AuthForm mode="register" next={safeNext(next)} />
    </div>
  )
}
