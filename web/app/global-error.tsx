"use client"

export default function GlobalError({
  reset,
}: {
  error: Error
  reset: () => void
}) {
  return (
    <html lang="id">
      <body
        style={{
          fontFamily: "system-ui, sans-serif",
          textAlign: "center",
          padding: "4rem 1rem",
        }}
      >
        <h1>Terjadi kesalahan</h1>
        <p>Maaf, aplikasi tidak bisa dimuat. Coba muat ulang halaman.</p>
        <button onClick={() => window.location.reload()}>Coba lagi</button>
      </body>
    </html>
  )
}
