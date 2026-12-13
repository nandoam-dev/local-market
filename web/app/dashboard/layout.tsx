import { redirect } from "next/navigation"
import { getMe } from "@/lib/session"
import { DashboardNav } from "@/components/dashboard/dashboard-nav"

export default async function DashboardLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const me = await getMe()
  if (!me) redirect("/masuk?next=/dashboard")

  return (
    <div className="space-y-6">
      {me.seller && <DashboardNav storeHref={`/toko/${me.seller.slug}`} />}
      {children}
    </div>
  )
}
