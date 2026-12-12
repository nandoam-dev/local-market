"use client"

import Link from "next/link"
import { useRouter } from "next/navigation"
import { startTransition, useEffect } from "react"
import { Button, buttonVariants } from "@/components/ui/button"
import { cn } from "@/lib/utils"

export function ErrorView({
  error,
  reset,
  homeHref = "/",
  homeLabel = "Ke beranda",
}: {
  error: Error & { digest?: string }
  reset: () => void
  homeHref?: string
  homeLabel?: string
}) {
  const router = useRouter()

  useEffect(() => {
    console.error(error) // swap for Sentry or similar before launch
  }, [error])

  function retry() {
    startTransition(() => {
      router.refresh() // re-fetch the server components
      reset() // then re-render the boundary's children
    })
  }

  return (
    <div className="space-y-4 py-16 text-center">
      <h1 className="text-2xl font-semibold">Terjadi kesalahan</h1>
      <p className="mx-auto max-w-md text-muted-foreground">
        Maaf, halaman ini tidak bisa dimuat. Coba lagi sebentar lagi.
      </p>
      {error.digest && (
        <p className="text-xs text-muted-foreground">Kode: {error.digest}</p>
      )}
      <div className="flex justify-center gap-2">
        <Button onClick={retry}>Coba lagi</Button>
        <Link
          href={homeHref}
          className={cn(buttonVariants({ variant: "outline" }))}
        >
          {homeLabel}
        </Link>
      </div>
    </div>
  )
}
