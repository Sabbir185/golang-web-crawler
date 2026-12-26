import type { Metadata } from "next";
import { Hanken_Grotesk, JetBrains_Mono } from "next/font/google";
import { Sidebar } from "@/components/shell/sidebar";
import "./globals.css";

const hanken = Hanken_Grotesk({ variable: "--font-hanken", subsets: ["latin"] });
const mono = JetBrains_Mono({ variable: "--font-mono-code", subsets: ["latin"] });

export const metadata: Metadata = {
  title: { default: "Crawlify", template: "%s · Crawlify" },
  description: "Paste a link and get its items as an Excel or JSON file.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className={`${hanken.variable} ${mono.variable} antialiased`}>
      <body className="font-sans lg:grid lg:min-h-dvh lg:grid-cols-[17rem_minmax(0,1fr)]">
        <Sidebar />
        <main className="min-w-0">{children}</main>
      </body>
    </html>
  );
}
