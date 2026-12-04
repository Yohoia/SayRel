"use client";

import { motion } from "framer-motion";
import AskAnythingDemo from "@/components/AskAnythingDemo";

export default function AskAnything() {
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
          随心问
        </motion.h2>
        <div className="flex flex-col gap-12 lg:flex-row lg:items-center">
          <div className="w-full lg:w-[583px]">
            <h3 className="mb-4 text-[30px] leading-[34px] font-bold text-ink">
              开口提问，马上得到答案
            </h3>
            <p className="text-lg leading-[28px] text-muted">
              按下 Fn + Space，说出问题或操作指令。SayRel 理解当前语境，通过语音完成提问、文本编辑与快速操作。
            </p>
          </div>
          <div className="hw-demo-frame min-h-[542px] flex-1">
            <AskAnythingDemo />
          </div>
        </div>
      </div>
    </section>
  );
}
