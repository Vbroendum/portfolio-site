/**
 * The site's Content Security Policy. proxy.ts builds one per request, because
 * the nonce has to be unguessable and different every time.
 *
 * Next.js reads the nonce back out of the request's CSP header and puts it on
 * the inline scripts it emits. That only works on pages rendered per request,
 * which every page here is; a statically prerendered page would lose its
 * scripts.
 */
const API_ORIGIN = new URL(
  process.env.NEXT_PUBLIC_API_URL?.trim() || "http://localhost:8080",
).origin;

const isDev = process.env.NODE_ENV === "development";

export function contentSecurityPolicy(nonce: string): string {
  return [
    "default-src 'self'",
    // No 'strict-dynamic': it would switch off 'self', and with it the
    // same-origin script Cloudflare injects to decode email addresses.
    // React needs eval in development only.
    `script-src 'self' 'nonce-${nonce}'${isDev ? " 'unsafe-eval'" : ""}`,
    // next/image positions images with style attributes, which cannot carry a
    // nonce.
    "style-src 'self' 'unsafe-inline'",
    "font-src 'self'",
    // Markdown images, demo videos and demo iframes are URLs the owner types
    // into the CMS, so any https host is allowed. The API is listed for local
    // development, where it is plain http.
    `img-src 'self' data: blob: https: ${API_ORIGIN}`,
    `media-src 'self' https: ${API_ORIGIN}`,
    "frame-src 'self' https:",
    // The CMS calls the API from the browser; development adds hot reload.
    `connect-src 'self' ${API_ORIGIN}${isDev ? " ws:" : ""}`,
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    "frame-ancestors 'self'",
  ].join("; ");
}
