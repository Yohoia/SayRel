import Link from "next/link";
import { Lockup } from "./Logo";

export default function SiteHeader() {
  return (
    <header className="sticky top-0 z-[1211] bg-white px-5 md:px-20">
      <div className="relative mx-auto flex max-w-[1440px] items-center justify-between py-5">
        <Link href="/" aria-label="SayRel" className="text-dock">
          <Lockup className="h-[36px] w-[164px]" />
        </Link>
      </div>
    </header>
  );
}
