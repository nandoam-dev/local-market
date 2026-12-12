import { ProductGridSkeleton } from "@/components/products/product-grid-skeleton"
import { Skeleton } from "@/components/ui/skeleton"

export default function Loading() {
  return (
    <div className="space-y-8" role="status" aria-label="Memuat">
      <div className="space-y-3">
        <Skeleton className="h-9 w-64" />
        <Skeleton className="h-4 w-80 max-w-full" />
        <Skeleton className="h-16 w-full max-w-2xl" />
      </div>
      <ProductGridSkeleton count={4} />
    </div>
  )
}
