"use client";

import { content } from "@/lib/content";

import { motion } from "framer-motion";
import Image from "next/image";

export default function Hero() {
  const t = content;
  const fullSlogan = `${t.hero.titleA}${t.hero.titleB}`;

  return (
    <section className="relative overflow-hidden pt-[128px] pb-[144px]">
      <div className="mx-auto max-w-[875px] px-5 text-center">
        <motion.h1
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.7 }}
          aria-label={fullSlogan}
          className="text-[96px] leading-[100px] font-medium tracking-[0.9px] max-md:text-[48px] max-md:leading-[56px] max-[374px]:text-[40px] max-[374px]:leading-[48px]"
        >
          <span className="text-ink">{t.hero.titleA}</span>
          <span className="text-faint">{t.hero.titleB}</span>
        </motion.h1>
        <motion.p
          initial={{ opacity: 0, y: 16 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.6, delay: 0.12 }}
          className="mx-auto mt-8 text-lg leading-[28px] text-muted"
        >
          {t.hero.sub}
        </motion.p>
        <motion.div
          initial={{ opacity: 0, y: 12 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.6, delay: 0.2 }}
          className="mt-8 flex justify-center"
        >
          <a
            href="#features"
            className="inline-flex items-center gap-2 rounded-full bg-dock px-8 py-[14px] text-lg font-semibold text-white transition-opacity hover:opacity-85"
          >
            <Image
              src="/brand-icons/apple.svg"
              alt=""
              width={16}
              height={20}
              priority
              aria-hidden
            />
            {t.hero.primary}
          </a>
        </motion.div>
      </div>
    </section>
  );
}
