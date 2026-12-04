import Link from "next/link";
import { LaptopMinimal } from "lucide-react";
import { Lockup } from "./Logo";

export default function SiteFooter() {
  return (
    <footer className="site-footer relative h-[220px] overflow-hidden md:h-[320px]">
      <div aria-hidden="true" className="site-footer-background absolute inset-0" />
      <span
        aria-hidden="true"
        className="absolute bottom-[42px] left-1/2 w-full max-w-[1057px] -translate-x-1/2 px-[33px] text-center text-[64px] font-semibold leading-[84px] tracking-[-0.05em] text-ink/[0.035] md:bottom-[58px] md:text-[110px] md:leading-[110px]"
      >
        SayRel
      </span>
      <div className="relative z-10 mx-auto flex h-full max-w-[1440px] flex-col justify-end gap-5 px-6 pb-8 md:flex-row md:items-end md:justify-between md:px-20">
        <Lockup className="h-[36px] w-[164px] text-dock" />
      </div>
      <div className="absolute bottom-8 right-6 z-20 flex items-center gap-2 text-sm text-muted md:right-20">
        <span className="whitespace-nowrap">© 2026 SayRel</span>
        <Link
          href="/log"
          aria-label="开发日志"
          title="开发日志"
          className="flex h-10 w-10 items-center justify-center rounded-lg text-muted transition-colors hover:text-ink"
        >
          <LaptopMinimal size={20} strokeWidth={1.8} aria-hidden="true" />
        </Link>
      </div>
    </footer>
  );
}
