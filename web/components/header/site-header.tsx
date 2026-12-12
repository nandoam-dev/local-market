import Link from "next/link"
import { buttonVariants } from "@/components/ui/button"
import { getMe } from "@/lib/session"
import { logout } from "@/app/actions"
import { cn } from "@/lib/utils"

export async function SiteHeader() {
  const me = await getMe()

  return (
    <header className="sticky top-0 z-40 border-b bg-background/95 backdrop-blur supports-backdrop-filter:bg-background/80">
      <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4">
        <div className="flex items-center gap-6">
          <Link
            href="/"
            className="text-lg font-semibold tracking-tight text-primary"
          >
            Pasar Kriya
          </Link>
          <nav className="hidden items-center gap-4 text-sm sm:flex">
            <Link
              href="/"
              className="text-muted-foreground hover:text-foreground"
            >
              Jelajahi
            </Link>
            <Link
              href="/toko"
              className="text-muted-foreground hover:text-foreground"
            >
              Toko
            </Link>
          </nav>
        </div>

        <div className="flex items-center gap-2">
          {me ? (
            <>
              <Link
                href="/dashboard"
                className={cn(
                  buttonVariants({
                    variant: me.seller ? "secondary" : "default",
                    size: "sm",
                  })
                )}
              >
                {me.seller ? "Dasbor Toko" : "Mulai Berjualan"}
              </Link>
              <form action={logout}>
                <button
                  type="submit"
                  className={cn(
                    buttonVariants({ variant: "ghost", size: "sm" })
                  )}
                >
                  Keluar
                </button>
              </form>
            </>
          ) : (
            <>
              <Link
                href="/masuk"
                className={cn(buttonVariants({ variant: "ghost", size: "sm" }))}
              >
                Masuk
              </Link>
              <Link
                href="/daftar"
                className={cn(buttonVariants({ size: "sm" }))}
              >
                Daftar
              </Link>
            </>
          )}
        </div>
      </div>
    </header>
  )
}
