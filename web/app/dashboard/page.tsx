import { redirect } from "next/navigation"
import { ShopForm } from "@/components/dashboard/shop-form"
import { getMe } from "@/lib/session"

export const metadata = { title: "Dashboard" }

export default async function DashboardPage() {
  const me = await getMe()
  if (!me) redirect("/masuk?next=/dashboard")
  if (me.seller) redirect("/dashboard/produk")

  return (
    <div className="mx-auto max-w-xl space-y-6 md:p-3">
      <div className="space-y-1">
        <h1 className="text-2xl font-semibold tracking-tight">
          Buka toko Anda
        </h1>
        <p className="text-sm text-muted-foreground">
          Isi data toko. Anda bisa mengubahnya kapan saja.
        </p>
      </div>
      <ShopForm />
    </div>
  )
}
