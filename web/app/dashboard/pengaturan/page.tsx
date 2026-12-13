import { ShopForm } from "@/components/dashboard/shop-form"
import { requireSeller } from "@/lib/dashboard"

export const metadata = { title: "Pengaturan toko" }

export default async function SettingsPage() {
  const seller = await requireSeller()
  return (
    <div className="max-w-xl space-y-6 md:p-3">
      <h1 className="text-2xl font-semibold tracking-tight">Pengaturan toko</h1>
      <ShopForm seller={seller} />
    </div>
  )
}
