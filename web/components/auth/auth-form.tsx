"use client"

import { useState } from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"

type Mode = "login" | "register"

function messageFor(status: number, apiError?: string) {
  if (status === 401) return "Email atau kata sandi salah."
  if (status === 409) return "Email ini sudah terdaftar. Silakan masuk."
  if (status === 400 || status === 422)
    return apiError ?? "Periksa kembali isian Anda."
  return "Terjadi kesalahan. Coba lagi sebentar lagi."
}

export function AuthForm({ mode, next }: { mode: Mode; next: string }) {
  const router = useRouter()
  const [error, setError] = useState<string | null>(null)
  const [pending, setPending] = useState(false)
  const isLogin = mode === "login"

  async function onSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setError(null)
    setPending(true)

    const form = new FormData(e.currentTarget)
    const payload = Object.fromEntries(form) as Record<string, string>

    try {
      const res = await fetch(`/api/auth/${mode}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      })
      if (!res.ok) {
        const data = await res.json().catch(() => ({}))
        setError(messageFor(res.status, data.error))
        return
      }
      router.push(next)
      router.refresh() // re-render the header with the logged-in state
    } catch {
      setError("Tidak dapat terhubung ke server.")
    } finally {
      setPending(false)
    }
  }

  return (
    <form onSubmit={onSubmit} className="space-y-4" noValidate={false}>
      {!isLogin && (
        <div className="space-y-2">
          <Label htmlFor="name">Nama</Label>
          <Input id="name" name="name" autoComplete="name" required />
        </div>
      )}
      <div className="space-y-2">
        <Label htmlFor="email">Email</Label>
        <Input
          id="email"
          name="email"
          type="email"
          autoComplete="email"
          required
        />
      </div>
      <div className="space-y-2">
        <Label htmlFor="password">Kata sandi</Label>
        <Input
          id="password"
          name="password"
          type="password"
          autoComplete={isLogin ? "current-password" : "new-password"}
          minLength={isLogin ? undefined : 8}
          required
        />
        {!isLogin && (
          <p className="text-xs text-muted-foreground">Minimal 8 karakter.</p>
        )}
      </div>

      {error && (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}

      <Button type="submit" className="w-full" disabled={pending}>
        {pending ? "Memproses..." : isLogin ? "Masuk" : "Daftar"}
      </Button>

      <p className="text-center text-sm text-muted-foreground">
        {isLogin ? (
          <>
            Belum punya akun?{" "}
            <Link
              href="/daftar"
              className="text-primary underline-offset-4 hover:underline"
            >
              Daftar
            </Link>
          </>
        ) : (
          <>
            Sudah punya akun?{" "}
            <Link
              href="/masuk"
              className="text-primary underline-offset-4 hover:underline"
            >
              Masuk
            </Link>
          </>
        )}
      </p>
    </form>
  )
}
