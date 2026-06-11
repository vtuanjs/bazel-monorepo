import { redirect } from "@/navigation";

export default async function RootPage({
  params,
}: {
  params: Promise<{ locale: string }>;
}) {
  const { locale } = await params;
  // The private layout enforces auth and bounces to /login when needed.
  redirect({ href: "/dashboard", locale });
}
