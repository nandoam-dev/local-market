export function safeNext(next: string | undefined, fallback = "/") {
  if (next && next.startsWith("/") && !next.startsWith("//")) return next
  return fallback
}
