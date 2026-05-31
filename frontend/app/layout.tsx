import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Application Maturity Assessment",
  description: "Analyze web applications — the good, the bad, and the ugly",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body className="gradient-bg min-h-screen antialiased">{children}</body>
    </html>
  );
}
