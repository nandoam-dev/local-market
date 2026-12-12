import Link from "next/link"
import { redirect } from "next/navigation"
import { getMe } from "@/lib/session"

export default async function DashboardLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const me = await getMe()
  if (!me) redirect("/masuk?next=/dashboard")

  return (
    <div className="space-y-6">
      {me.seller && (
        <nav className="flex flex-wrap items-center gap-4 border-b pb-3 text-sm">
          <Link
            href="/dashboard/produk"
            className="font-medium hover:text-primary"
          >
            Produk
          </Link>
          <Link
            href="/dashboard/pengaturan"
            className="font-medium hover:text-primary"
          >
            Pengaturan toko
          </Link>
          <Link
            href={`/toko/${me.seller.slug}`}
            className="ml-auto text-muted-foreground hover:text-foreground"
          >
            Lihat toko →
          </Link>
        </nav>
      )}
      {children}
    </div>
  )
}
