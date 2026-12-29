import { cvPdfResponse } from "@/lib/cv-pdf";
import { DEFAULT_LOCALE } from "@/lib/i18n/config";

export const dynamic = "force-dynamic";

export function GET(request: Request) {
  const download = new URL(request.url).searchParams.get("download") === "1";
  return cvPdfResponse(DEFAULT_LOCALE, download);
}
