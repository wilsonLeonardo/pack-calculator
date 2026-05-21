import { NextRequest, NextResponse } from "next/server";

const API_URL = process.env.API_URL ?? "http://localhost:8080";

type Context = { params: Promise<{ slug: string[] }> };

async function proxy(req: NextRequest, context: Context) {
  const { slug } = await context.params;
  const url = `${API_URL}/api/${slug.join("/")}`;

  const res = await fetch(url, {
    method: req.method,
    headers: { "Content-Type": "application/json" },
    body: req.method !== "GET" ? await req.text() : undefined,
  });

  const data = await res.json();
  return NextResponse.json(data, { status: res.status });
}

export const GET = proxy;
export const POST = proxy;
export const PUT = proxy;