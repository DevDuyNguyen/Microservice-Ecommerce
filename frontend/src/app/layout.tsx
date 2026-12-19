import type { Metadata } from "next";
import { Inter, Lora } from "next/font/google";

import { Footer } from "@/components/layout/footer";
import { Header } from "@/components/layout/header";
import { AppProviders } from "@/providers";

import "./globals.css";

const inter = Inter({
  variable: "--font-inter",
  subsets: ["latin", "vietnamese"],
});

const lora = Lora({
  variable: "--font-lora",
  subsets: ["latin", "vietnamese"],
});

export const metadata: Metadata = {
  title: {
    default: "Mộc Thư — Nhà sách trực tuyến",
    template: "%s | Mộc Thư",
  },
  description: "Nhà sách trực tuyến với sách tiếng Việt và ngoại văn, chọn lọc cho mọi ngăn kệ.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="vi" className={`${inter.variable} ${lora.variable} h-full antialiased`}>
      <body className="flex min-h-full flex-col">
        <AppProviders>
          <Header />
          {/* Pages own their width/background (hero and login are full-bleed) */}
          <main className="flex flex-1 flex-col">{children}</main>
          <Footer />
        </AppProviders>
      </body>
    </html>
  );
}
