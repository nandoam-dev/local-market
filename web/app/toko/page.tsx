import Link from "next/link"
import { apiFetch } from "@/lib/api"
import type { Seller } from "@/lib/types"

export const metadata = { title: "Toko" }

export default async function ShopsPage() {
  const sellers = await apiFetch<Seller[]>("/sellers")

  return (
    <div className="space-y-6 md:p-3">
      <h1 className="text-2xl font-semibold tracking-tight">Toko pengrajin</h1>
      {sellers.length === 0 ? (
        <p className="text-muted-foreground">Belum ada toko.</p>
      ) : (
        <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {sellers.map((s) => (
            <li key={s.id}>
              <Link
                href={`/toko/${s.slug}`}
                className="block space-y-1 rounded-lg border p-4 hover:bg-accent"
              >
                <p className="font-medium">{s.shop_name}</p>
                <p className="text-sm text-muted-foreground">{s.city}</p>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
