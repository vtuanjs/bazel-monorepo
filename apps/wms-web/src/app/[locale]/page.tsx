import { routes } from "@/config";
import { redirect } from "@/navigation";

export default async function RootPage({
  params,
}: {
  params: Promise<{ locale: string }>;
}) {
  const { locale } = await params;
  redirect({ href: routes.dashboard, locale });
}
