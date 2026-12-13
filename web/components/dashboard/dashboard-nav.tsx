"use client"

import Link from "next/link"
import { usePathname } from "next/navigation"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"

const items = [
  { value: "/dashboard/produk", label: "Produk" },
  { value: "/dashboard/pengaturan", label: "Pengaturan toko" },
]

export function DashboardNav({ storeHref }: { storeHref: string }) {
  const pathname = usePathname()

  // Match nested routes too, e.g. /dashboard/produk/baru
  const active = items.find((i) => pathname.startsWith(i.value))?.value

  return (
    <div className="flex flex-wrap items-center gap-4 border-b pb-3">
      <Tabs value={active ?? ""}>
        <TabsList variant="line">
          {items.map((item) => (
            <TabsTrigger
              key={item.value}
              value={item.value}
              nativeButton={false}
              render={<Link href={item.value} />}
            >
              {item.label}
            </TabsTrigger>
          ))}
        </TabsList>
      </Tabs>

      <Link
        href={storeHref}
        className="ml-auto text-sm text-muted-foreground hover:text-foreground"
      >
        Lihat toko →
      </Link>
    </div>
  )
}
