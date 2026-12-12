import { ProductGridSkeleton } from "@/components/products/product-grid-skeleton"
import { Skeleton } from "@/components/ui/skeleton"

export default function Loading() {
  return (
    <div className="space-y-8" role="status" aria-label="Memuat">
      <div className="space-y-2">
        <Skeleton className="h-9 w-72" />
        <Skeleton className="h-5 w-96 max-w-full" />
      </div>
      <Skeleton className="h-9 w-full" />
      <ProductGridSkeleton />
    </div>
  )
}
