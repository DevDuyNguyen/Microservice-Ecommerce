import "server-only";

/**
 * Server-side environment config. Read env vars here only,
 * so every other file imports typed values instead of process.env.
 */
export const env = {
  apiGatewayUrl: process.env.API_GATEWAY_URL ?? "http://localhost:8080",
  /** Name of the JWT cookie the backend sets, and that we store on the Next.js domain. */
  authCookieName: process.env.AUTH_COOKIE_NAME ?? "access_token",
  isProduction: process.env.NODE_ENV === "production",
  /** true → answer API calls from src/mocks instead of the real gateway. */
  realApiPaths: (process.env.REAL_API_PATHS ?? "").split(",").map((p) => p.trim()).filter(Boolean),
  useMockApi: process.env.MOCK_API === "true",
};
