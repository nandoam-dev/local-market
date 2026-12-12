import { Skeleton } from "@/components/ui/skeleton"

export default function Loading() {
  return (
    <div
      className="grid gap-8 lg:grid-cols-2"
      role="status"
      aria-label="Memuat"
    >
      <Skeleton className="aspect-square w-full rounded-lg" />
      <div className="space-y-4">
        <Skeleton className="h-4 w-24" />
        <Skeleton className="h-8 w-3/4" />
        <Skeleton className="h-8 w-40" />
        <Skeleton className="h-11 w-64" />
        <Skeleton className="h-32 w-full" />
      </div>
    </div>
  )
}
