import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "SayRel | 实际智能的AI语音听写",
  description:
    "SayRel 是 macOS 上的 AI 语音输入：按住快捷键说话，松开即成干净、可直接发送的文字。",
  icons: { icon: "/brand/sayrel-symbol.svg" },
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="zh-CN">
      <body className="font-sans text-ink antialiased">
        {children}
      </body>
    </html>
  );
}
