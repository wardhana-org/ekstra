import type { Metadata } from "next";
import "./globals.css";
import { SiteHeader } from "@/features/auth/components/site-header";

export const metadata: Metadata = {
  title: "Ekstra",
  description: "A home for creators and the people who support their work.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body>
        <SiteHeader />
        <main id="main">{children}</main>
        <footer><p>Ekstra · A home for creative work.</p></footer>
      </body>
    </html>
  );
}
