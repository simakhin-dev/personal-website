import type { NextConfig } from "next"

const BACKEND_API_URL = process.env.BACKEND_API_URL
if (!BACKEND_API_URL) {
	throw new Error("missing BACKEND_API_URL in .env")
}

const nextConfig: NextConfig = {
	async rewrites() {
    return [
      {
        source: "/api/:path*",
        destination: `${BACKEND_API_URL}/:path*`,
      },
    ]
  },
}

export default nextConfig
