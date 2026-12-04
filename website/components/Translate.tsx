"use client";

import { content } from "@/lib/content";

import { motion } from "framer-motion";
import TranslationDemo from "@/components/TranslationDemo";

export default function Translate() {
  const t = content;

  return (
    <section className="pb-[160px]">
      <div className="mx-auto max-w-[1440px] px-5">
        <motion.h2
          initial={{ opacity: 0, y: 16 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.6 }}
          className="mb-24 text-center text-[72px] leading-[88px] font-medium tracking-[0.68px] text-ink"
        >
          {t.translate.eyebrow}
        </motion.h2>
        <div className="flex flex-col gap-12 lg:flex-row lg:items-center">
          <div className="w-full lg:w-[583px]">
            <h3 className="mb-4 text-[30px] leading-[34px] font-bold text-ink">
              {t.translate.title}
            </h3>
            <p className="text-lg leading-[28px] text-muted">{t.translate.sub}</p>
          </div>
          <div className="translation-demo-frame min-h-[542px] flex-1">
            <TranslationDemo />
          </div>
        </div>
      </div>
    </section>
  );
}
