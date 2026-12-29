import { NextResponse } from "next/server";

import { cvPdfResponse } from "@/lib/cv-pdf";
import { isLocale } from "@/lib/i18n/config";

export const dynamic = "force-dynamic";

export async function GET(
  request: Request,
  { params }: { params: Promise<{ lang: string }> },
) {
  const { lang } = await params;
  if (!isLocale(lang)) return new NextResponse("not found", { status: 404 });
  const download = new URL(request.url).searchParams.get("download") === "1";
  return cvPdfResponse(lang, download);
}
