import type { NextConfig } from "next"

const nextConfig: NextConfig = {
  images: {
    dangerouslyAllowLocalIP: true, // dev only
    remotePatterns: [{ protocol: "http", hostname: "localhost", port: "9000" }],
  },
}

export default nextConfig
