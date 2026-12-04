"use client";

import { content } from "@/lib/content";

import { motion } from "framer-motion";

type StatProps = {
  label: string;
  value: string;
  unit: string;
};

function StatBlock({ label, value, unit }: StatProps) {
  return (
    <div className="rounded-xl bg-white/75 px-5 py-5 text-left">
      <p className="text-base font-semibold text-ink">{label}</p>
      <p className="mt-1 flex items-baseline gap-2 text-5xl font-semibold text-ink">
        {value}
        <span className="text-lg font-normal text-muted">{unit}</span>
      </p>
    </div>
  );
}

function DemoVideo({
  src,
  poster,
  className,
}: {
  src: string;
  poster: string;
  className?: string;
}) {
  return (
    <video
      className={`w-full object-contain ${className ?? ""}`}
      autoPlay
      loop
      muted
      playsInline
      preload="auto"
      poster={poster}
    >
      <source src={src} type="video/webm" />
    </video>
  );
}

export default function SpeedComparison() {
  const t = content;

  return (
    <section className="mx-auto max-w-[1440px] px-5 pb-[160px]">
      <motion.div
        initial={{ opacity: 0, y: 24 }}
        whileInView={{ opacity: 1, y: 0 }}
        viewport={{ once: true }}
        transition={{ duration: 0.7 }}
        className="flex flex-col items-center gap-4 md:flex-row"
      >
        <div
          className="flex h-[348px] w-full flex-col items-center justify-between rounded-2xl bg-cover bg-center p-3 pb-7 sm:h-[446px] md:h-[524px] md:flex-403"
          style={{ backgroundImage: "url(/homepage/SpeedDemoBg2.webp)" }}
        >
          <StatBlock
            label={t.speed.qwertyLabel}
            value={t.speed.qwertyValue}
            unit="wpm"
          />
          <div className="w-[160px] sm:w-[243px]">
            <DemoVideo
              src="/homepage/videos/hero_text_alpha.webm"
              poster="/homepage/hero_text_alpha.webp"
            />
          </div>
        </div>

        <div
          className="flex h-[348px] w-full flex-col items-center justify-between rounded-2xl bg-cover bg-center p-3 pb-7 sm:h-[446px] md:h-[524px] md:flex-846"
          style={{ backgroundImage: "url(/homepage/SpeedDemoBg1.webp)" }}
        >
          <div className="flex w-full flex-wrap justify-between gap-3 rounded-xl bg-white/80 px-5 py-5">
            <div>
              <p className="text-base font-semibold text-ink">
                {t.speed.sayrelLabel}
              </p>
              <p className="mt-1 flex items-baseline gap-2 text-5xl font-semibold text-ink">
                {t.speed.sayrelValue}
                <span className="text-lg font-normal text-muted">wpm</span>
              </p>
            </div>
            <div className="text-right">
              <p className="text-base font-semibold text-ink">
                {t.speed.savingLabel}
              </p>
              <p className="mt-1 flex items-baseline justify-end gap-1 text-5xl font-semibold text-ink">
                1天<span className="text-lg font-normal text-muted">/周</span>
              </p>
            </div>
          </div>
          <div className="w-full max-w-[359px] sm:max-w-[489px] md:max-w-[676px]">
            <DemoVideo
              src="/homepage/videos/hero_voice_alpha.webm"
              poster="/homepage/hero_voice_alpha.webp"
            />
          </div>
        </div>
      </motion.div>
    </section>
  );
}
