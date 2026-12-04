"use client";

import { content } from "@/lib/content";

import Image from "next/image";
import { motion } from "framer-motion";

export default function Features() {
  const t = content;
  const basic = t.features.items.slice(0, 5);
  const visual = t.features.items.slice(5);

  return (
    <section id="features" className="pb-[160px]">
      <div className="mx-auto max-w-[1440px] px-5">
        <motion.h2
          initial={{ opacity: 0, y: 16 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.6 }}
          className="mb-24 text-center text-[72px] leading-[88px] font-medium tracking-[0.68px] text-ink"
        >
          {t.features.eyebrow}
        </motion.h2>

        <div className="space-y-24">
          {basic.map((item, index) => (
            <motion.article
              key={item.title}
              initial={{ opacity: 0, y: 20 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true }}
              transition={{ duration: 0.6, delay: index * 0.02 }}
              className="flex flex-col gap-12 lg:flex-row lg:items-center"
            >
              <div className="w-full lg:w-[583px]">
                <h3 className="mb-4 text-[30px] leading-[34px] font-bold text-ink">
                  {item.title}
                </h3>
                <p className="max-w-[583px] text-lg leading-[28px] text-muted">
                  {item.desc}
                </p>
              </div>
              <div className="min-h-[542px] flex-1">
                <Image
                  src={item.image ?? ""}
                  alt={item.title}
                  width={800}
                  height={542}
                  className="h-full min-h-[542px] w-full rounded-3xl object-cover"
                />
              </div>
            </motion.article>
          ))}
        </div>

        <div className="mt-24 grid gap-6 lg:grid-cols-2">
          {visual.map((item, index) => (
            <motion.article
              key={item.title}
              initial={{ opacity: 0, y: 24 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true }}
              transition={{ duration: 0.6, delay: index * 0.03 }}
              className="overflow-hidden rounded-[32px] bg-[#77777708]"
            >
              <Image
                src={item.image ?? ""}
                alt={item.title}
                width={700}
                height={447}
                className="aspect-[700/447] w-full object-cover"
              />
              <div className="px-6 pt-6 pb-6">
                <h3 className="mb-3 text-[30px] leading-[34px] font-bold text-ink">
                  {item.title}
                </h3>
                <p className="text-base leading-[24px] text-muted">{item.desc}</p>
              </div>
            </motion.article>
          ))}
        </div>
      </div>
    </section>
  );
}
