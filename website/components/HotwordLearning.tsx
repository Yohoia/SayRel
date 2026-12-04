"use client";

import { content } from "@/lib/content";
import { motion } from "framer-motion";
import HotwordLearningDemo from "@/components/HotwordLearningDemo";

export default function HotwordLearning() {
  return (
    <section className="pb-[160px]">
      <div className="mx-auto max-w-[1440px] px-5">
        <motion.h2
          initial={{ opacity: 0, y: 16 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.6 }}
          className="mb-24 text-center text-[72px] leading-[88px] font-medium text-ink"
        >
          {content.ask.eyebrow}
        </motion.h2>
        <div className="flex flex-col gap-12 lg:flex-row lg:items-center">
          <div className="w-full lg:w-[583px]">
            <h3 className="mb-4 text-[30px] leading-[34px] font-bold text-ink">{content.ask.title}</h3>
            <p className="text-lg leading-[28px] text-muted">{content.ask.sub}</p>
          </div>
          <div className="hw-demo-frame min-h-[542px] flex-1">
            <HotwordLearningDemo />
          </div>
        </div>
      </div>
    </section>
  );
}
